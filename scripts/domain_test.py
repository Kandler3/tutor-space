"""Exercise both API processes against a shared, disposable PostgreSQL database."""
import json
import os
import secrets
import threading
import unittest
from concurrent.futures import ThreadPoolExecutor
from urllib.error import HTTPError
from urllib.request import Request, urlopen

PORTS = [int(os.getenv("API_PORT", "8080")), int(os.getenv("SECOND_API_PORT", "8081"))]


def request(method, path, token=None, body=None, instance=0):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    data = json.dumps(body).encode() if body is not None else None
    req = Request(f"http://127.0.0.1:{PORTS[instance]}/api/{path}", data, headers, method=method)
    try:
        response = urlopen(req, timeout=8)
    except HTTPError as err:
        response = err
    with response:
        return response.status, json.loads(response.read() or b"null")


class DomainTest(unittest.TestCase):
    def call(self, status, *args, **kwargs):
        code, result = request(*args, **kwargs)
        self.assertEqual(code, status, f"{args[0]} {args[1]} returned {code}")
        return result

    def account(self, role):
        creds = {"login": "test_" + secrets.token_hex(8), "password": secrets.token_hex(16)}
        profile = self.call(201, "POST", "register", body=dict(creds, name="Test", role=role))
        token = self.call(200, "POST", "login", body=creds)["token"]
        return profile["user"]["id"], token

    def setUp(self):
        _, self.tutor = self.account("tutor")
        self.student_id, self.student = self.account("student")
        self.other_id, self.other = self.account("student")
        self.link = self.invite(self.student_id)

    def invite(self, student_id):
        return self.call(201, "POST", "links", self.tutor, {"student_id": student_id})["id"]

    def accept(self, link, token):
        self.call(200, "POST", f"links/{link}/accept", token)

    def race(self, *actions):
        gate = threading.Barrier(len(actions))
        def execute(action):
            gate.wait(timeout=5)
            return action()
        with ThreadPoolExecutor(len(actions)) as pool:
            return list(pool.map(execute, actions))

    def test_booking_contention_and_stale_cancel(self):
        slot_body = {"starts_at": "2027-01-01T10:00:00Z", "ends_at": "2027-01-01T11:00:00Z"}
        slots = self.race(
            lambda: request("POST", "slots", self.tutor, slot_body),
            lambda: request("POST", "slots", self.tutor, slot_body, instance=1))
        self.assertCountEqual([status for status, _ in slots], [201, 409])
        slot = next(row["id"] for status, row in slots if status == 201)
        book = f"slots/{slot}/book"
        self.call(201, "POST", "slots", self.tutor, dict(starts_at=slot_body["ends_at"], ends_at="2027-01-01T12:00:00Z"))
        self.call(403, "POST", book, self.student)
        self.call(404, "POST", f"links/{self.link}/accept", self.other)
        self.accept(self.link, self.student)
        self.accept(self.invite(self.other_id), self.other)
        results = self.race(
            lambda: request("POST", book, self.student),
            lambda: request("POST", book, self.other, instance=1))
        self.assertCountEqual([status for status, _ in results], [201, 409])
        first = next(row for status, row in results if status == 201)
        remaining = self.other if first["student_id"] == self.student_id else self.student
        old = "bookings/" + first["id"]
        self.call(404, "DELETE", old, remaining)
        self.call(200, "DELETE", old, self.tutor)
        new = self.call(201, "POST", book, remaining)
        self.call(200, "DELETE", old, self.tutor)
        rows = self.call(200, "GET", "bookings", self.tutor, instance=1)
        self.assertEqual([r["id"] for r in rows if not r["cancelled"]], [new["id"]])
        self.assertNotIn(slot, [r["id"] for r in self.call(200, "GET", "slots", remaining)])
        links = self.call(200, "GET", "links", remaining)
        self.call(200, "DELETE", "links/" + links[0]["id"], remaining)
        self.call(200, "DELETE", "bookings/" + new["id"], remaining)
        self.call(403, "POST", book, remaining)


    def test_concurrent_review_and_replacement(self):
        self.accept(self.link, self.student)
        item = self.call(201, "POST", "homework", self.tutor, {
            "student_id": self.student_id, "description": "Review", "due_at": "2027-01-15T12:00:00Z"})
        hw = "homework/" + item["id"]
        first = self.call(200, "PUT", hw + "/solution", self.student, {"text": "first"})
        grade = {"revision": first["revision"], "grade": 0, "comment": "Reviewed first"}
        reviewed, replaced = self.race(
            lambda: request("POST", hw + "/grade", self.tutor, grade),
            lambda: request("PUT", hw + "/solution", self.student, {"text": "second"}, instance=1))
        self.assertCountEqual([reviewed[0], replaced[0]], [200, 409])
        final = self.call(200, "GET", hw, self.student)
        expected = ("first", 1, 0) if reviewed[0] == 200 else ("second", 2, None)
        self.assertEqual((final["solution"], final["revision"], final["grade"]), expected)

    def test_submission_revision_and_link_history(self):
        body = {"student_id": self.student_id, "description": "Explain the solution", "due_at": "2020-01-01T00:00:00Z"}
        self.call(403, "POST", "homework", self.tutor, body)
        self.accept(self.link, self.student)
        item = self.call(201, "POST", "homework", self.tutor, body)
        hw = "homework/" + item["id"]
        self.call(404, "GET", hw, self.other)
        self.call(404, "PUT", hw + "/solution", self.other, {"text": "other"})
        self.call(200, "DELETE", "links/" + self.link, self.student)
        self.call(403, "POST", "homework", self.tutor, body)
        _, new_tutor = self.account("tutor")
        invitation = self.call(201, "POST", "links", new_tutor, {"student_id": self.student_id})
        self.accept(invitation["id"], self.student)
        self.assertEqual(self.call(200, "GET", "homework", new_tutor), [])
        self.call(404, "GET", hw, new_tutor)
        self.call(200, "PUT", hw + "/solution", self.student, {"text": "first"})
        seen = self.call(200, "GET", hw, self.tutor)
        self.call(200, "PUT", hw + "/solution", self.student, {"text": "second"})
        grade = {"revision": seen["revision"], "grade": 9, "comment": "Reviewed"}
        self.call(409, "POST", hw + "/grade", self.tutor, grade)
        current = self.call(200, "GET", hw, self.tutor)
        self.assertIsNone(current["grade"])
        self.assertEqual(current["solution"], "second")
        grade["revision"] = current["revision"]
        self.call(403, "POST", hw + "/grade", self.student, grade)
        self.call(200, "POST", hw + "/grade", self.tutor, grade, instance=1)
        self.call(409, "PUT", hw + "/solution", self.student, {"text": "third"})
        final = self.call(200, "GET", hw, self.student)
        self.assertEqual((final["solution"], final["grade"], final["comment"]), ("second", 9, "Reviewed"))


if __name__ == "__main__":
    unittest.main(verbosity=2)

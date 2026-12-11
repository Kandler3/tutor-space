"""Run in the local ZAP container on the check-profile network, with the daemon on 8090."""
import collections
import http.client
import json
import re
import sys
import time
import unittest
from urllib.request import urlopen

import domain_test

ZAP = "http://127.0.0.1:8090"
coverage = collections.Counter()


def zap_view(path):
    with urlopen(ZAP + "/JSON/" + path, timeout=5) as response:
        return json.load(response)


def proxied(method, path, token=None, body=None, instance=0):
    host = ["api", "api2"][instance]
    headers = {"Host": host + ":8080", "Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    data = json.dumps(body).encode() if body is not None else None
    target = f"http://{host}:8080/api/{path}"
    conn = http.client.HTTPConnection("127.0.0.1", 8090, timeout=12)
    try:
        conn.request(method, target, data, headers)
        response = conn.getresponse()
        result = json.loads(response.read() or b"null")
        route = re.sub(r"[a-f0-9-]{36}", "{id}", path)
        coverage[(method, route, bool(token), response.status)] += 1
        return response.status, result
    finally:
        conn.close()


def main():
    domain_test.request = proxied
    tests = unittest.defaultTestLoader.loadTestsFromTestCase(domain_test.DomainTest)
    if not unittest.TextTestRunner(stream=sys.stderr).run(tests).wasSuccessful():
        return 1
    for _ in range(60):
        if zap_view("pscan/view/recordsToScan/")["recordsToScan"] == "0":
            break
        time.sleep(1)
    else:
        raise RuntimeError("passive scan queue did not drain")
    alerts = zap_view("core/view/alerts/")["alerts"]
    report = {
        "scanner": "OWASP ZAP " + zap_view("core/view/version/")["version"],
        "mode": "passive, authenticated synthetic tutor and student workflows",
        "sites": sorted(zap_view("core/view/sites/")["sites"]),
        "requests": [dict(method=m, path=p, authenticated=a, status=s, count=n)
                     for (m, p, a, s), n in sorted(coverage.items())],
        "alerts": [dict(rule=a["pluginId"], name=a["alert"], risk=a["risk"],
                        method=a["method"], url=a["url"].split("?")[0]) for a in alerts],
    }
    if not all(f"http://{host}:8080" in report["sites"] for host in ("api", "api2")):
        raise RuntimeError("expected API sites missing from ZAP history")
    print(json.dumps(report, indent=2))
    return 0


if __name__ == "__main__":
    sys.exit(main())

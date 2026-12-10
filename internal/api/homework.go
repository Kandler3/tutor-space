package api

import (
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

type assignmentInput struct {
	Student     string    `json:"student_id"`
	Description string    `json:"description"`
	Due         time.Time `json:"due_at"`
}
type solutionInput struct {
	Text string `json:"text"`
}
type gradeInput struct {
	Revision int64  `json:"revision"`
	Grade    *int   `json:"grade"`
	Comment  string `json:"comment"`
}

func validText(value string, max int) bool {
	return strings.TrimSpace(value) != "" && !strings.ContainsRune(value, 0) && utf8.RuneCountInString(value) <= max
}
func (s *Server) homeworkRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/homework", s.assign)
	mux.HandleFunc("GET /api/homework", s.list(s.store.HomeworkList))
	mux.HandleFunc("GET /api/homework/{id}", s.object("", 200, s.store.Homework))
	mux.HandleFunc("PUT /api/homework/{id}/solution", s.submit)
	mux.HandleFunc("POST /api/homework/{id}/grade", s.grade)
}
func (s *Server) assign(w http.ResponseWriter, r *http.Request) {
	user, ok := s.actor(w, r, "tutor")
	if !ok {
		return
	}
	var in assignmentInput
	if !readJSON(w, r, &in) {
		return
	}
	if !uuidPattern.MatchString(in.Student) || !validText(in.Description, 2000) || in.Due.IsZero() {
		writeError(w, 400, "invalid_assignment")
		return
	}
	data, err := s.store.Assign(r.Context(), user, in.Student, in.Description, in.Due)
	s.domainResult(w, 201, data, err)
}
func (s *Server) submit(w http.ResponseWriter, r *http.Request) {
	user, ok := s.actor(w, r, "student")
	if !ok {
		return
	}
	id := r.PathValue("id")
	var in solutionInput
	if !readJSON(w, r, &in) {
		return
	}
	if !uuidPattern.MatchString(id) || !validText(in.Text, 2000) {
		writeError(w, 400, "invalid_solution")
		return
	}
	data, err := s.store.Submit(r.Context(), user, id, in.Text)
	s.domainResult(w, 200, data, err)
}
func (s *Server) grade(w http.ResponseWriter, r *http.Request) {
	user, ok := s.actor(w, r, "tutor")
	if !ok {
		return
	}
	id := r.PathValue("id")
	var in gradeInput
	if !readJSON(w, r, &in) {
		return
	}
	if !uuidPattern.MatchString(id) || in.Revision < 1 || in.Grade == nil || *in.Grade < 0 || *in.Grade > 10 || !validText(in.Comment, 1000) {
		writeError(w, 400, "invalid_grade")
		return
	}
	data, err := s.store.Grade(r.Context(), user, id, in.Revision, *in.Grade, in.Comment)
	s.domainResult(w, 200, data, err)
}

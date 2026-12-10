package api

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Kandler3/tutor-space/internal/store"
	"net/http"
	"regexp"
)

var uuidPattern = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")

type studentInput struct {
	Student string `json:"student_id"`
}

type domainAction func(context.Context, string, string) (json.RawMessage, error)

func (s *Server) actor(w http.ResponseWriter, r *http.Request, role string) (string, bool) {
	user, _, ok := s.authenticate(w, r)
	if !ok {
		return "", false
	}
	if role != "" && user.Role != role {
		writeError(w, 403, "forbidden")
		return "", false
	}
	return user.ID, true
}
func (s *Server) domainResult(w http.ResponseWriter, status int, data json.RawMessage, err error) {
	switch {
	case err == nil:
		writeJSON(w, status, data)
	case errors.Is(err, store.ErrNotFound):
		writeError(w, 404, "not_found")
	case errors.Is(err, store.ErrConflict):
		writeError(w, 409, "conflict")
	case errors.Is(err, store.ErrForbidden):
		writeError(w, 403, "forbidden")
	default:
		s.internalError(w, "domain_operation")
	}
}
func (s *Server) object(role string, status int, action domainAction) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := s.actor(w, r, role)
		if !ok {
			return
		}
		id := r.PathValue("id")
		if !uuidPattern.MatchString(id) {
			writeError(w, 400, "invalid_id")
			return
		}
		if r.Method != "GET" && r.ContentLength != 0 {
			writeError(w, 400, "unexpected_body")
			return
		}
		data, err := action(r.Context(), user, id)
		s.domainResult(w, status, data, err)
	}
}
func (s *Server) list(action func(context.Context, string) (json.RawMessage, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := s.actor(w, r, "")
		if !ok {
			return
		}
		data, err := action(r.Context(), user)
		s.domainResult(w, 200, data, err)
	}
}
func (s *Server) invite(w http.ResponseWriter, r *http.Request) {
	user, ok := s.actor(w, r, "tutor")
	if !ok {
		return
	}
	var in studentInput
	if !readJSON(w, r, &in) {
		return
	}
	if !uuidPattern.MatchString(in.Student) {
		writeError(w, 400, "invalid_student_id")
		return
	}
	data, err := s.store.Invite(r.Context(), user, in.Student)
	s.domainResult(w, 201, data, err)
}
func (s *Server) domainRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/links", s.invite)
	mux.HandleFunc("GET /api/links", s.list(s.store.Links))
	mux.HandleFunc("POST /api/links/{id}/accept", s.object("student", 200, s.store.Accept))
	mux.HandleFunc("DELETE /api/links/{id}", s.object("", 200, s.store.EndLink))
}

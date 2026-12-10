package api

import (
	"net/http"
	"time"
)

type slotInput struct {
	Start time.Time `json:"starts_at"`
	End   time.Time `json:"ends_at"`
}

func (s *Server) scheduleRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/slots", s.createSlot)
	mux.HandleFunc("GET /api/slots", s.list(s.store.Slots))
	mux.HandleFunc("POST /api/slots/{id}/book", s.object("student", 201, s.store.Book))
	mux.HandleFunc("GET /api/bookings", s.list(s.store.Bookings))
	mux.HandleFunc("DELETE /api/bookings/{id}", s.object("", 200, s.store.CancelBooking))
}
func (s *Server) createSlot(w http.ResponseWriter, r *http.Request) {
	user, ok := s.actor(w, r, "tutor")
	if !ok {
		return
	}
	var in slotInput
	if !readJSON(w, r, &in) {
		return
	}
	if in.Start.IsZero() || !in.End.Truncate(time.Microsecond).After(in.Start.Truncate(time.Microsecond)) {
		writeError(w, 400, "invalid_interval")
		return
	}
	data, err := s.store.CreateSlot(r.Context(), user, in.Start, in.End)
	s.domainResult(w, 201, data, err)
}

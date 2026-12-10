package store

import (
	"context"
	"encoding/json"
	"time"
)

func (s *Store) CreateSlot(ctx context.Context, user string, start, end time.Time) (json.RawMessage, error) {
	return s.result(ctx, ErrNotFound, `INSERT INTO slots(tutor_id,starts_at,ends_at) VALUES($1,$2,$3) RETURNING to_jsonb(slots)`, user, start, end)
}
func (s *Store) Slots(ctx context.Context, user string) (json.RawMessage, error) {
	return s.result(ctx, ErrNotFound, `SELECT COALESCE(jsonb_agg(to_jsonb(s) ORDER BY starts_at,id),'[]') FROM slots s
 WHERE s.tutor_id=$1 OR (EXISTS (SELECT 1 FROM links l WHERE l.tutor_id=s.tutor_id AND l.student_id=$1 AND l.state='active')
 AND NOT EXISTS (SELECT 1 FROM bookings b WHERE b.slot_id=s.id AND NOT b.cancelled))`, user)
}
func (s *Store) Book(ctx context.Context, user, id string) (json.RawMessage, error) {
	// Hold the active link through the insert so ending it serializes with booking.
	return s.result(ctx, ErrForbidden, `WITH eligible AS (
 SELECT s.id FROM slots s JOIN links l ON l.tutor_id=s.tutor_id
 WHERE s.id=$2 AND l.student_id=$1 AND l.state='active' FOR SHARE OF l)
 INSERT INTO bookings(slot_id,student_id) SELECT id,$1 FROM eligible RETURNING to_jsonb(bookings)`, user, id)
}
func (s *Store) Bookings(ctx context.Context, user string) (json.RawMessage, error) {
	return s.result(ctx, ErrNotFound, `SELECT COALESCE(jsonb_agg(to_jsonb(lesson) ORDER BY starts_at,id),'[]') FROM (
 SELECT b.id,b.slot_id,b.student_id,b.cancelled,s.tutor_id,s.starts_at,s.ends_at
 FROM bookings b JOIN slots s ON s.id=b.slot_id WHERE $1 IN (b.student_id,s.tutor_id)) lesson`, user)
}
func (s *Store) CancelBooking(ctx context.Context, user, id string) (json.RawMessage, error) {
	return s.result(ctx, ErrNotFound, `UPDATE bookings b SET cancelled=true FROM slots s WHERE b.id=$2 AND s.id=b.slot_id
 AND $1 IN (b.student_id,s.tutor_id) RETURNING to_jsonb(b)`, user, id)
}

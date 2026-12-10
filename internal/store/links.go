package store

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrConflict = errors.New("conflict")
var ErrForbidden = errors.New("forbidden")

// Domain queries return only the columns selected for the API.
func (s *Store) result(ctx context.Context, missing error, query string, args ...any) (json.RawMessage, error) {
	var data json.RawMessage
	err := s.pool.QueryRow(ctx, query, args...).Scan(&data)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, missing
	}
	var dbErr *pgconn.PgError
	if errors.As(err, &dbErr) && (dbErr.Code == "23505" || dbErr.Code == "23P01") {
		return nil, ErrConflict
	}
	return data, err
}

func (s *Store) Invite(ctx context.Context, tutor, student string) (json.RawMessage, error) {
	return s.result(ctx, ErrNotFound, `INSERT INTO links(tutor_id,student_id)
 SELECT $1,id FROM users WHERE id=$2 AND role='student'
 RETURNING to_jsonb(links)`, tutor, student)
}
func (s *Store) Links(ctx context.Context, user string) (json.RawMessage, error) {
	return s.result(ctx, ErrNotFound, `SELECT COALESCE(jsonb_agg(to_jsonb(l) ORDER BY l.id),'[]') FROM links l
 WHERE $1 IN (l.tutor_id,l.student_id)`, user)
}
func (s *Store) Accept(ctx context.Context, user, id string) (json.RawMessage, error) {
	return s.result(ctx, ErrNotFound, `UPDATE links SET state='active' WHERE id=$2 AND student_id=$1 AND state='pending' RETURNING to_jsonb(links)`, user, id)
}
func (s *Store) EndLink(ctx context.Context, user, id string) (json.RawMessage, error) {
	return s.result(ctx, ErrNotFound, `UPDATE links SET state='ended' WHERE id=$2 AND $1 IN (tutor_id,student_id) RETURNING to_jsonb(links)`, user, id)
}

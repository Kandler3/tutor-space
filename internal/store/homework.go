package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

func (s *Store) Assign(ctx context.Context, user, student, description string, due time.Time) (json.RawMessage, error) {
	return s.result(ctx, ErrForbidden, `WITH eligible AS (
 SELECT tutor_id,student_id FROM links WHERE tutor_id=$1 AND student_id=$2 AND state='active' FOR SHARE)
 INSERT INTO homework(tutor_id,student_id,description,due_at) SELECT tutor_id,student_id,$3,$4 FROM eligible
 RETURNING to_jsonb(homework)`, user, student, description, due)
}
func (s *Store) HomeworkList(ctx context.Context, user string) (json.RawMessage, error) {
	return s.result(ctx, ErrNotFound, `SELECT COALESCE(jsonb_agg(to_jsonb(h) ORDER BY due_at,id),'[]') FROM homework h WHERE $1 IN (tutor_id,student_id)`, user)
}
func (s *Store) Homework(ctx context.Context, user, id string) (json.RawMessage, error) {
	return s.result(ctx, ErrNotFound, `SELECT to_jsonb(h) FROM homework h WHERE id=$2 AND $1 IN (tutor_id,student_id)`, user, id)
}

// A failed conditional update is a conflict only for a participant who can see this object.
func (s *Store) homeworkUpdate(ctx context.Context, user, id, query string, fields ...any) (json.RawMessage, error) {
	args := append([]any{user, id}, fields...)
	data, err := s.result(ctx, ErrNotFound, query, args...)
	if !errors.Is(err, ErrNotFound) {
		return data, err
	}
	_, err = s.Homework(ctx, user, id)
	if err != nil {
		return nil, err
	}
	return nil, ErrConflict
}
func (s *Store) Submit(ctx context.Context, user, id, solution string) (json.RawMessage, error) {
	return s.homeworkUpdate(ctx, user, id, `UPDATE homework SET solution=$3, revision=revision+1
 WHERE student_id=$1 AND id=$2 AND grade IS NULL RETURNING to_jsonb(homework)`, solution)
}
func (s *Store) Grade(ctx context.Context, user, id string, revision int64, grade int, comment string) (json.RawMessage, error) {
	return s.homeworkUpdate(ctx, user, id, `UPDATE homework SET grade=$4, comment=$5
 WHERE tutor_id=$1 AND id=$2 AND revision=$3 AND solution IS NOT NULL AND grade IS NULL RETURNING to_jsonb(homework)`, revision, grade, comment)
}

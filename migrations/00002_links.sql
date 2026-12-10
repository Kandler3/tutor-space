-- +goose Up
CREATE TABLE links (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tutor_id uuid NOT NULL REFERENCES users(id),
    student_id uuid NOT NULL REFERENCES users(id),
    state text NOT NULL DEFAULT 'pending' CHECK (state IN ('pending','active','ended')),
    CHECK (tutor_id <> student_id)
);
CREATE UNIQUE INDEX links_open_pair ON links(tutor_id, student_id) WHERE state <> 'ended';
-- +goose Down
DROP TABLE links;

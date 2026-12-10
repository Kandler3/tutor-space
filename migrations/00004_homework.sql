-- +goose Up
CREATE TABLE homework (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 tutor_id uuid NOT NULL REFERENCES users(id),
 student_id uuid NOT NULL REFERENCES users(id),
 description text NOT NULL CHECK (char_length(description) BETWEEN 1 AND 2000),
 due_at timestamptz NOT NULL,
 solution text CHECK (char_length(solution) BETWEEN 1 AND 2000),
 revision bigint NOT NULL DEFAULT 0,
 grade integer CHECK (grade BETWEEN 0 AND 10),
 comment text CHECK (char_length(comment) BETWEEN 1 AND 1000),
 CHECK ((grade IS NULL) = (comment IS NULL)),
 CHECK ((revision=0 AND solution IS NULL AND grade IS NULL) OR (revision>0 AND solution IS NOT NULL))
);
-- +goose Down
DROP TABLE homework;

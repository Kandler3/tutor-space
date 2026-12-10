-- +goose Up
CREATE EXTENSION IF NOT EXISTS btree_gist;
CREATE TABLE slots (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 tutor_id uuid NOT NULL REFERENCES users(id),
 starts_at timestamptz NOT NULL,
 ends_at timestamptz NOT NULL,
 CHECK (starts_at < ends_at),
 EXCLUDE USING gist (tutor_id WITH =, tstzrange(starts_at,ends_at,'[)') WITH &&)
);
CREATE TABLE bookings (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 slot_id uuid NOT NULL REFERENCES slots(id),
 student_id uuid NOT NULL REFERENCES users(id),
 cancelled boolean NOT NULL DEFAULT false
);
CREATE UNIQUE INDEX one_active_booking ON bookings(slot_id) WHERE NOT cancelled;
-- +goose Down
DROP TABLE bookings;
DROP TABLE slots;

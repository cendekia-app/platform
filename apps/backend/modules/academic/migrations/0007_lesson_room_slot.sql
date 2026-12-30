-- +goose NO TRANSACTION
-- +goose Up
CREATE UNIQUE INDEX CONCURRENTLY lesson_room_slot ON lesson (unit_id,school_year_id,weekday,number,lower(room)) WHERE room <> '';

-- +goose Down
DROP INDEX CONCURRENTLY lesson_room_slot;

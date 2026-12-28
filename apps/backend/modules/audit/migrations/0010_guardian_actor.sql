-- +goose Up
-- Guardians sign in and act themselves (spec 0036); the trail must not call them staff.
ALTER TABLE entry DROP CONSTRAINT entry_actor_kind_check;
ALTER TABLE entry ADD CONSTRAINT entry_actor_kind_check
    CHECK (actor_kind IN ('staff', 'console', 'system', 'guardian_pin', 'guardian')) NOT VALID;
ALTER TABLE entry VALIDATE CONSTRAINT entry_actor_kind_check;
ALTER TABLE read_entry DROP CONSTRAINT read_entry_actor_kind_check;
ALTER TABLE read_entry ADD CONSTRAINT read_entry_actor_kind_check
    CHECK (actor_kind IN ('staff', 'console', 'system', 'guardian_pin', 'guardian')) NOT VALID;
ALTER TABLE read_entry VALIDATE CONSTRAINT read_entry_actor_kind_check;

-- +goose Down
-- The trail is append-only, so rows written meanwhile stay and only new ones are checked.
ALTER TABLE entry DROP CONSTRAINT entry_actor_kind_check;
ALTER TABLE entry ADD CONSTRAINT entry_actor_kind_check
    CHECK (actor_kind IN ('staff', 'console', 'system', 'guardian_pin')) NOT VALID;
ALTER TABLE read_entry DROP CONSTRAINT read_entry_actor_kind_check;
ALTER TABLE read_entry ADD CONSTRAINT read_entry_actor_kind_check
    CHECK (actor_kind IN ('staff', 'console', 'system', 'guardian_pin')) NOT VALID;

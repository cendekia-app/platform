-- +goose Up
-- The teacher of a subject who leads no class (spec 0033 BR-005).
ALTER TABLE membership_role DROP CONSTRAINT membership_role_role_check;
ALTER TABLE membership_role ADD CONSTRAINT membership_role_role_check CHECK (role IN ('operator', 'treasurer', 'teller',
    'homeroom_teacher', 'teacher', 'principal', 'foundation_board', 'guardian', 'console_staff'));

-- +goose Down
DELETE FROM membership_role WHERE role = 'teacher';
ALTER TABLE membership_role DROP CONSTRAINT membership_role_role_check;
ALTER TABLE membership_role ADD CONSTRAINT membership_role_role_check CHECK (role IN ('operator', 'treasurer', 'teller',
    'homeroom_teacher', 'principal', 'foundation_board', 'guardian', 'console_staff'));

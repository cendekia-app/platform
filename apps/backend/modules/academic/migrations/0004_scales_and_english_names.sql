-- +goose Up
-- The subject in English and the foreign scale it is graded on (spec 0067). Both are empty for most schools.
-- grade_limits holds the lowest score of each grade, from the best down; the last grade has no limit.
ALTER TABLE subject
    ADD COLUMN name_en text NOT NULL DEFAULT '' CHECK (length(name_en) <= 100 AND name_en = btrim(name_en)),
    ADD COLUMN scale text NOT NULL DEFAULT '' CHECK (scale IN ('', 'igcse', 'igcse_9_1', 'as_level', 'a_level', 'ib_myp', 'ib_dp')),
    ADD COLUMN grade_limits integer[] NOT NULL DEFAULT '{}' CHECK (cardinality(grade_limits) <= 9),
    ADD CONSTRAINT subject_scale_has_limits CHECK ((scale = '') = (cardinality(grade_limits) = 0)),
    ADD CONSTRAINT subject_scale_needs_scores CHECK (scale = '' OR reporting = 'score');
GRANT UPDATE (name_en, scale, grade_limits) ON subject TO cendekia_app;

-- +goose Down
ALTER TABLE subject
    DROP CONSTRAINT subject_scale_needs_scores,
    DROP CONSTRAINT subject_scale_has_limits,
    DROP COLUMN grade_limits,
    DROP COLUMN scale,
    DROP COLUMN name_en;

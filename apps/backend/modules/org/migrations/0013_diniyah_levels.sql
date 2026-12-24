-- +goose Up
-- Madrasah diniyah takmiliyah has three levels (spec 0062). The new check allows more than the old one, so no row fails.
ALTER TABLE unit DROP CONSTRAINT unit_level_check;
ALTER TABLE unit ADD CONSTRAINT unit_level_check
    CHECK (level IN ('tk', 'ra', 'sd', 'mi', 'smp', 'mts', 'sma', 'ma', 'smk', 'pesantren', 'mdt_ula', 'mdt_wustha', 'mdt_ulya'));

-- +goose Down
ALTER TABLE unit DROP CONSTRAINT unit_level_check;
ALTER TABLE unit ADD CONSTRAINT unit_level_check
    CHECK (level IN ('tk', 'ra', 'sd', 'mi', 'smp', 'mts', 'sma', 'ma', 'smk', 'pesantren'));

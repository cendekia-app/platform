-- +goose Up
ALTER TABLE deposit ALTER COLUMN class_group_id DROP NOT NULL;
ALTER TABLE deposit ADD CONSTRAINT deposit_class_group_channel CHECK (channel <> 'collective' OR class_group_id IS NOT NULL);

-- +goose Down
ALTER TABLE deposit DROP CONSTRAINT deposit_class_group_channel;
ALTER TABLE deposit ALTER COLUMN class_group_id SET NOT NULL;

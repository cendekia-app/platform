-- +goose Up
-- A correction must directly succeed the current record. Append also checks its effective date.
-- +goose StatementBegin
CREATE FUNCTION billing.advance_activation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.unit_id <> OLD.unit_id OR NEW.foundation_id <> OLD.foundation_id OR NOT EXISTS (
        SELECT FROM billing.activation_record
        WHERE id=NEW.record_id AND unit_id=OLD.unit_id AND foundation_id=OLD.foundation_id AND supersedes=OLD.record_id
    ) THEN
        RAISE EXCEPTION 'activation must advance to its direct successor' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER advance_activation BEFORE UPDATE ON billing.activation_current
FOR EACH ROW EXECUTE FUNCTION billing.advance_activation();

-- +goose Down
DROP TRIGGER advance_activation ON billing.activation_current;
DROP FUNCTION billing.advance_activation();

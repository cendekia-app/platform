-- +goose Up
-- What an order of this child asked for. It holds the child's orders, so a request sent twice at once waits for the first.
-- +goose StatementBegin
CREATE FUNCTION family_ordered(wanted uuid) RETURNS TABLE (variant_id uuid, quantity integer)
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = coop, pg_temp
    AS $$
BEGIN
    IF tenancy.family_child() IS NULL OR tenancy.family_pupil() IS NOT NULL THEN
        RETURN;
    END IF;
    PERFORM pg_advisory_xact_lock(hashtextextended('coop.order:' || tenancy.family_child()::text, 0));
    RETURN QUERY SELECT l.variant_id, l.quantity FROM coop.customer_order o JOIN coop.order_line l ON (l.unit_id, l.order_id) = (o.unit_id, o.id)
        WHERE o.unit_id = tenancy.family_unit() AND o.student_id = tenancy.family_child() AND o.id = wanted;
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION family_ordered(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION family_ordered(uuid) TO cendekia_family;

-- +goose Down
DROP FUNCTION family_ordered(uuid);

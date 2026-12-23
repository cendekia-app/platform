package postgres

// handoverMustCount is the single SQL predicate matching domain.Handover.MustCount:
// it holds for a handover h when counter (nullable uuid) may still count or
// recount h, so h's expected amount must not be disclosed to counter
// (spec 0012 FR-007, BR-002).
func handoverMustCount(counter, today string) string {
	return `(` + counter + `::uuid IS NOT NULL
 AND h.holder_staff_id<>` + counter + `
 AND h.created_by<>` + counter + `
 AND (h.status='open' OR (h.status='disputed' AND h.business_date>=` + today + `
  AND NOT EXISTS (SELECT FROM handover_count c
   WHERE c.unit_id=h.unit_id AND c.handover_id=h.id AND c.counted_by=` + counter + `
   AND c.version>(SELECT min(c0.version) FROM handover_count c0 WHERE c0.unit_id=h.unit_id AND c0.handover_id=h.id)))))`
}

// lineHiddenFromCounter reports whether the deposit line identified by lineExpr
// belongs to a handover that counter must still count or recount.
func lineHiddenFromCounter(lineExpr, counter, today string) string {
	return `EXISTS (SELECT FROM handover_line hl JOIN handover h ON (h.unit_id,h.id)=(hl.unit_id,hl.handover_id)
 WHERE hl.deposit_line_id=` + lineExpr + ` AND ` + handoverMustCount(counter, today) + `)`
}

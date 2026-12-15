package ledger

// The ledger engine publishes and consumes no events (spec 0011 BR-009).
// Callers publish their own domain events and write audit entries in the same
// transaction as Post or Reverse; the nightly reconcile job reports anomalies
// through the structured log pipeline.

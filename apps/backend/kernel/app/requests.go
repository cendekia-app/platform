package app

// OnceKey makes a retry return what the first request created.
type OnceKey struct {
	Key string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One key per submission, reused for retries."`
}

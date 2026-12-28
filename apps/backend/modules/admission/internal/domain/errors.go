package domain

import "errors"

// What admission refuses. The http adapter gives each one its problem.
var (
	ErrOff            = errors.New("admission: switched off for this unit")
	ErrNoStaff        = errors.New("admission: the account has no staff record")
	ErrUnavailable    = errors.New("admission: a source is unavailable")
	ErrNotFound       = errors.New("admission: not found")
	ErrReused         = errors.New("admission: idempotency key reused")
	ErrSamePerson     = errors.New("admission: same person refused")
	ErrIntakeState    = errors.New("admission: the wave does not allow this now")
	ErrIntakeDay      = errors.New("admission: outside the wave's days")
	ErrYearEnded      = errors.New("admission: the school year has ended")
	ErrScoreForbidden = errors.New("admission: the first grade level is never ranked by score")
	ErrDuplicate      = errors.New("admission: the child already has a live application")
	ErrState          = errors.New("admission: the application does not allow this now")
	ErrOfferExpired   = errors.New("admission: the offer has expired")
	ErrNothingReady   = errors.New("admission: no application is ready")
	ErrTooEarly       = errors.New("admission: the wave still takes applications")
	ErrWaiting        = errors.New("admission: a proposal is already waiting")
	ErrStale          = errors.New("admission: an application changed since the proposal")
	ErrNoFreeSeat     = errors.New("admission: no free seat")
	ErrNoPage         = errors.New("admission: no such page")
	ErrNoOwn          = errors.New("admission: no submission has this code")
	ErrOnlineClosed   = errors.New("admission: the wave takes no online submission now")
	ErrSubmission     = errors.New("admission: the submission does not allow this now")
	ErrPhoto          = errors.New("admission: not a photo we keep")
	ErrAddressTaken   = errors.New("admission: the address belongs to another unit")
	ErrCentralOff     = errors.New("admission: central admissions are off for this unit")
	ErrNotOffice      = errors.New("admission: only the office of the foundation does this")
	ErrSensitive      = errors.New("admission: the caller may not open answers about health or income")
	ErrStepForbidden  = errors.New("admission: these children take no test")
	ErrSessionFull    = errors.New("admission: the session is full")
	ErrHasResult      = errors.New("admission: the step has a result")
	ErrSessionUsed    = errors.New("admission: children are placed in the session")
	ErrNoSeatToMove   = errors.New("admission: no free seat to move")
	ErrNoReserve      = errors.New("admission: no reserve waits")
)

// VersionError is an edit of something that changed since it was read.
type VersionError struct{ Current int32 }

func (*VersionError) Error() string { return "admission: stale version" }

// TieError names the applications that rank equally across the last seat.
type TieError struct{ Numbers []int32 }

func (*TieError) Error() string { return "admission: equal rank across the last seat" }

// FieldError is one field of a request that breaks a rule.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return "admission: " + e.Field }

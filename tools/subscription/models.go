package subscription

// StatusOK and StatusFailure report whether refreshing a single subscription
// succeeded or failed.
const (
	// StatusOK reports that the subscription was refreshed successfully.
	StatusOK int = iota
	// StatusFailure reports that the refresh failed.
	StatusFailure
)

// Result is the outcome of refreshing a single subscription.
type Result struct {
	subscription string
	status       int
	error        error
}

// Subscription returns the ID of the subscription that was refreshed.
func (r Result) Subscription() string {
	return r.subscription
}

// Status returns StatusOK or StatusFailure.
func (r Result) Status() int {
	return r.status
}

// Error describes why the refresh failed, or nil on success.
func (r Result) Error() error {
	return r.error
}

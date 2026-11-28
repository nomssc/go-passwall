package subscription

const (
	StatusOK int = iota
	StatusFailure
)

type Result struct {
	subscription string

	status int
	error  error
}

func (r Result) Subscription() string {
	return r.subscription
}

func (r Result) Status() int {
	return r.status
}

func (r Result) Error() error {
	return r.error
}

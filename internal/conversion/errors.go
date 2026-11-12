package converter

import "errors"

var (
	ErrForbidData        = errors.New("conversion: forbid data")
	ErrForbidDestination = errors.New("conversion: forbid destination")
)

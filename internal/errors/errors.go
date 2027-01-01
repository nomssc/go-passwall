// Package errors defines sentinel errors shared across go-passwall packages.
package errors

import (
	"errors"

	openwrtrpc "github.com/nomssc/go-openwrt/tools/rpc"
)

var (
	// ErrArgumentsMalformed is returned when an argument is empty or otherwise
	// unusable.
	ErrArgumentsMalformed = errors.New("arguments are malformed")
	// ErrContentsDamaged is returned when UCI configuration cannot be read or
	// mapped to a Node or NodeList.
	ErrContentsDamaged = errors.New("contents are damaged")
	// ErrUtilityNotInstalled is returned when the test script or its runtime is
	// missing on the host.
	ErrUtilityNotInstalled = openwrtrpc.ErrUtilityNotInstalled
)

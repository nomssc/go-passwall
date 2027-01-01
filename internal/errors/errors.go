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
	// ErrContentsDamaged is returned when configuration or command output cannot
	// be read or parsed.
	ErrContentsDamaged = errors.New("contents are damaged")
	// ErrUtilityNotInstalled is returned when a required utility is missing on
	// the host.
	ErrUtilityNotInstalled = openwrtrpc.ErrUtilityNotInstalled
)

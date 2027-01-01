package app

import (
	"context"

	gouci "github.com/nomssc/go-openwrt/uci"
	openwrterrors "github.com/nomssc/go-passwall/internal/errors"
)

// ErrArgumentsMalformed, ErrMemoryRanDry, ErrPermissionsMissed,
// ErrContentsDamaged, ErrPathNotFound and ErrUtilityNotInstalled are sentinel
// errors returned by this package.
var (
	// ErrMemoryRanDry is returned by UCI when the host is out of memory.
	ErrMemoryRanDry = gouci.ErrMemoryRanDry
	// ErrPermissionsMissed is returned when a UCI operation is not permitted.
	ErrPermissionsMissed = gouci.ErrPermissionsMissed
	// ErrPathNotFound is returned when a UCI section or option does not exist.
	ErrPathNotFound = gouci.ErrPathNotFound
)

var (
	// ErrArgumentsMalformed is returned when an argument is empty or otherwise
	// unusable.
	ErrArgumentsMalformed = openwrterrors.ErrArgumentsMalformed
	// ErrUtilityNotInstalled is returned when a required utility is missing.
	ErrUtilityNotInstalled = openwrterrors.ErrUtilityNotInstalled
	// ErrContentsDamaged is returned when UCI configuration cannot be read or
	// mapped to a Node or NodeList.
	ErrContentsDamaged = openwrterrors.ErrContentsDamaged
)

// Configuerer is the subset of the UCI client used to read and modify
// Passwall2 configuration.
type Configuerer interface {
	// CommitContext persists pending changes below path.
	CommitContext(ctx context.Context, path ...string) error
	// RevertContext discards pending changes below path.
	RevertContext(ctx context.Context, path ...string) error
	// AddContext creates a new section of type tt and returns its ID.
	AddContext(ctx context.Context, tt string) (string, error)
	// DeleteContext removes the section or option at path.
	DeleteContext(ctx context.Context, path ...string) error
	// SetContext sets the option at path to value.
	SetContext(ctx context.Context, value string, path ...string) error
	// AddListContext appends value to the list option at path.
	AddListContext(ctx context.Context, value string, path ...string) error
	// DeleteListContext removes value from the list option at path.
	DeleteListContext(ctx context.Context, value string, path ...string) error
	// ShowContext returns the configuration below path.
	ShowContext(ctx context.Context, path ...string) (gouci.Config, error)
	// GetContext returns the values of the option at path.
	GetContext(ctx context.Context, path ...string) ([]string, error)
}

// UCI provides access to Passwall2 UCI configuration.
type UCI struct {
	config Configuerer
}

func (s *Service) UCI() *UCI {
	return s.uci
}

// Commit persists pending changes below path.
func (u *UCI) Commit(path ...string) error {
	return u.CommitContext(context.Background(), path...)
}

// Revert discards pending changes below path.
func (u *UCI) Revert(path ...string) error {
	return u.RevertContext(context.Background(), path...)
}

// CommitContext persists pending changes below path.
func (u *UCI) CommitContext(ctx context.Context, path ...string) error {
	return u.config.CommitContext(ctx, path...)
}

// RevertContext discards pending changes below path.
func (u *UCI) RevertContext(ctx context.Context, path ...string) error {
	return u.config.RevertContext(ctx, path...)
}

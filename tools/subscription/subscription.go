package subscription

import (
	"context"
	"errors"
	"fmt"
	"github.com/nomssc/go-passwall/tools/subscription/internal/utility"
)

var (
	ErrInvalidInput    = errors.New("invalid input")
	ErrUpdatingFailure = errors.New("updating failure")
	ErrEmptyResult     = errors.New("empty result")
)

type Connector interface {
	CloseContext(ctx context.Context) error
	Route() []string
	PrepareRemote(arguments []string) []string
}

type Updater interface {
	StartContext(ctx context.Context, target ...string) error
}

type Subscription struct {
	utility Updater

	connection Connector
}

func New(connection Connector) *Subscription {
	return &Subscription{
		utility: utility.New(connection),

		connection: connection,
	}
}

func (s *Subscription) CloseContext(ctx context.Context) error {
	return s.connection.CloseContext(ctx)
}

func (s *Subscription) StartContext(ctx context.Context, target ...string) error {
	if len(target) == 0 {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}

	err := s.utility.StartContext(ctx, target...)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUpdatingFailure, err)
	}

	return nil
}

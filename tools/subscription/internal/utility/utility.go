package utility

import (
	"context"
	"errors"
	"fmt"
	"passwallswitch/internal/pkg/go-openwrt/tools/execution"
	"passwallswitch/internal/pkg/go-openwrt/tools/validation"
	"strings"
)

var (
	ErrInvalidInput     = errors.New("invalid input")
	ErrWrongQuery       = errors.New("wrong query")
	ErrExecutionFailure = errors.New("execution failure")
)

type Connector interface {
	Route() []string
	PrepareRemote(arguments []string) []string
}

type Executor interface {
	RunContext(ctx context.Context, command string, arguments ...string) (string, error)
}

type Utility struct {
	connection Connector
	execution  Executor

	agent  string
	binary string
}

func New(connection Connector) *Utility {
	return &Utility{
		connection: connection,
		execution:  execution.New(),

		agent:  "lua",
		binary: "/usr/share/passwall2/subscribe.lua",
	}
}

func (u *Utility) StartContext(ctx context.Context, target ...string) error {
	if len(target) == 0 {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}

	for _, t := range target {
		if !validation.IsValidSection(t) {
			return fmt.Errorf("%w, unusable target", ErrInvalidInput)
		}
	}

	credentials := u.connection.Route()

	remote := u.connection.PrepareRemote([]string{
		u.agent,
		u.binary,
		"start",
		strings.Join(target, ","),
	})

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return fmt.Errorf("%w, some parts are missing", ErrWrongQuery)
	}

	_, err := u.execution.RunContext(ctx, command[0], command[1:]...)
	if err != nil {
		switch {
		case errors.Is(err, execution.ErrInvalidInput) || errors.Is(err, execution.ErrConnectionImpossible):
			return err
		default:
			return fmt.Errorf("%w: %w", ErrExecutionFailure, err)
		}
	}

	return nil
}

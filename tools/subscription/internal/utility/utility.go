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

	request := u.buildRequest("start", target...)
	if len(request) == 0 {
		return fmt.Errorf("%w, some parts are missing", ErrWrongQuery)
	}

	_, err := u.execution.RunContext(ctx, request[0], request[1:]...)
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

func (u *Utility) buildRequest(action string, target ...string) []string {
	if strings.TrimSpace(action) == "" || len(target) == 0 {
		return nil
	}

	credentials := u.connection.Route()
	if credentials == nil {
		return nil
	}

	remote := u.connection.PrepareRemote([]string{
		u.agent,
		u.binary,
		action,
		strings.Join(target, ","),
	})

	query := make([]string, 0, len(credentials)+len(remote))
	query = append(query, credentials...)
	query = append(query, remote...)

	if len(query) < 2 {
		return nil
	}

	return query
}

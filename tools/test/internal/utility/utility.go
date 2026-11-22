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

	binary string
}

func New(connection Connector) *Utility {
	return &Utility{
		connection: connection,
		execution:  execution.New(),

		binary: "/usr/share/passwall2/test.sh",
	}
}

func (u *Utility) LatencyURLContext(ctx context.Context, target string) (string, error) {
	if !validation.IsAlphanumeric(target) {
		return "", fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}

	request := u.buildRequest("url_test_node", target)
	if len(request) == 0 {
		return "", fmt.Errorf("%w, some parts are missing", ErrWrongQuery)
	}

	out, err := u.execution.RunContext(ctx, request[0], request[1:]...)
	if err != nil {
		switch {
		case errors.Is(err, execution.ErrInvalidInput) || errors.Is(err, execution.ErrConnectionImpossible):
			return "", err
		default:
			return "", fmt.Errorf("%w: %w", ErrExecutionFailure, err)
		}
	}

	return out, nil
}

func (u *Utility) buildRequest(strategy, target string) []string {
	if strings.TrimSpace(strategy) == "" || strings.TrimSpace(target) == "" {
		return nil
	}

	credentials := u.connection.Route()
	if credentials == nil {
		return nil
	}

	remote := u.connection.PrepareRemote([]string{
		u.binary,
		strategy,
		target,
	})

	query := make([]string, 0, len(credentials)+len(remote))
	query = append(query, credentials...)
	query = append(query, remote...)

	if len(query) < 2 {
		return nil
	}

	return query
}

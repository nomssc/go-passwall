package test

import (
	"context"
	"errors"
	"fmt"
	"github.com/nomssc/go-passwall/tools/test/internal/utility"
	"slices"
	"strings"
	"sync"
)

var (
	ErrInvalidInput     = errors.New("invalid input")
	ErrMeasuringFailure = errors.New("measuring failure")
	ErrEmptyResult      = errors.New("empty result")
)

type Connector interface {
	CloseContext(ctx context.Context) error
	Route() []string
	PrepareRemote(arguments []string) []string
}

type Measurer interface {
	LatencyURLContext(ctx context.Context, target string) (string, error)
}

type Test struct {
	utility Measurer

	connection Connector
}

func New(connection Connector) *Test {
	return &Test{
		utility: utility.New(connection),

		connection: connection,
	}
}

func (t *Test) CloseContext(ctx context.Context) error {
	return t.connection.CloseContext(ctx)
}

type resultStore struct {
	data []Result
	m    sync.Mutex
}

func (r *resultStore) Add(result Result) {
	r.m.Lock()
	r.data = append(r.data, result)
	r.m.Unlock()
}

func (r *resultStore) Result() []Result {
	return slices.Clone(r.data)
}

func (t *Test) MeasureLatencyContext(ctx context.Context, name ...string) ([]Result, error) {
	if len(name) == 0 {
		return nil, fmt.Errorf("%w, unusable name", ErrInvalidInput)
	}

	store := resultStore{
		data: make([]Result, 0, len(name)),
		m:    sync.Mutex{},
	}

	var wg sync.WaitGroup

	for _, n := range name {
		wg.Add(1)

		go func() {
			defer wg.Done()

			result := Result{name: n}

			if strings.TrimSpace(n) == "" {
				result.err = fmt.Errorf("%w, unusable target", ErrInvalidInput)
				store.Add(result)

				return
			}

			raw, err := t.utility.LatencyURLContext(ctx, n)
			if err != nil {
				result.err = fmt.Errorf("%w: %w", ErrMeasuringFailure, err)
				store.Add(result)

				return
			}

			code, latency := toLatency(raw)
			if code != 200 && code != 204 {
				switch code {
				case -1:
					result.err = fmt.Errorf("%w, no latency received", ErrEmptyResult)
				case 0:
					result.err = fmt.Errorf("%w, timed out", ErrEmptyResult)
				default:
					result.err = fmt.Errorf("%w, unexpected failure", ErrEmptyResult)
				}

				store.Add(result)

				return
			}

			result.latency = latency
			store.Add(result)
		}()
	}

	wg.Wait()

	return store.Result(), nil
}

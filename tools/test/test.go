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

type Config struct {
	ConcurrencyLimit uint
}

type Test struct {
	limit uint

	utility Measurer

	connection Connector
}

func New(connection Connector, config ...Config) *Test {
	var limit uint

	limit = 5

	if len(config) == 1 {
		if config[0].ConcurrencyLimit != 0 {
			limit = config[0].ConcurrencyLimit
		}
	}

	return &Test{
		limit: limit,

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
	defer r.m.Unlock()

	r.data = append(r.data, result)
}

func (r *resultStore) Result() []Result {
	r.m.Lock()
	defer r.m.Unlock()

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
	limiter := make(chan struct{}, t.limit)

	for _, n := range name {
		wg.Add(1)
		limiter <- struct{}{}

		go func() {
			defer wg.Done()
			defer func() { <-limiter }()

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

			code, latency, ok := toLatency(raw)
			if !ok {
				result.err = fmt.Errorf("%w, no latency received", ErrEmptyResult)
			} else {
				if code != 200 && code != 204 {
					switch code {
					case 0:
						result.err = fmt.Errorf("%w, timed out", ErrEmptyResult)
					default:
						result.err = fmt.Errorf("%w, unexpected failure", ErrEmptyResult)
					}
				}
			}

			result.latency = latency
			store.Add(result)
		}()
	}

	wg.Wait()

	return store.Result(), nil
}

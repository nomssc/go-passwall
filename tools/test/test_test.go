package test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type mockConnector struct {
	closeCtx []context.Context
	closeErr error
}

func (m *mockConnector) CloseContext(ctx context.Context) error {
	m.closeCtx = append(m.closeCtx, ctx)

	return m.closeErr
}

func (m *mockConnector) Route() []string {
	return nil
}

func (m *mockConnector) PrepareRemote(arguments []string) []string {
	return arguments
}

type measureCall struct {
	ctx    context.Context
	target string
}

type mockMeasurer struct {
	out string
	err error
	fn  func(ctx context.Context, target string) (string, error)

	m    sync.Mutex
	call []measureCall
}

func (m *mockMeasurer) LatencyURLContext(ctx context.Context, target string) (string, error) {
	m.m.Lock()
	m.call = append(m.call, measureCall{ctx: ctx, target: target})
	m.m.Unlock()

	if m.fn != nil {
		return m.fn(ctx, target)
	}

	return m.out, m.err
}

func (m *mockMeasurer) calls() []measureCall {
	m.m.Lock()
	defer m.m.Unlock()

	return append([]measureCall(nil), m.call...)
}

// Sentinels are all the errors that the package answers with itself. A case
// names the ones it expects, and every other one must be absent.
var sentinels = []error{ErrInvalidInput, ErrMeasuringFailure, ErrEmptyResult}

func requireOnly(t *testing.T, err error, want ...error) {
	t.Helper()

	for _, s := range sentinels {
		var wanted bool

		for _, w := range want {
			if errors.Is(w, s) {
				wanted = true
			}
		}

		if wanted {
			require.ErrorIs(t, err, s)
		} else {
			require.NotErrorIs(t, err, s)
		}
	}
}

func Test_New_Unit(t *testing.T) {
	connection := &mockConnector{}

	tests := []struct {
		name   string
		config []Config
		want   uint
	}{
		// Valid
		{name: "default limit", want: 5},
		{name: "zero keeps the default", config: []Config{{ConcurrencyLimit: 0}}, want: 5},
		{name: "one", config: []Config{{ConcurrencyLimit: 1}}, want: 1},
		{name: "seven", config: []Config{{ConcurrencyLimit: 7}}, want: 7},
		{name: "the largest value", config: []Config{{ConcurrencyLimit: ^uint(0)}}, want: ^uint(0)},

		// Config is optional, but only one is read
		{name: "two configs are ignored", config: []Config{{ConcurrencyLimit: 1}, {ConcurrencyLimit: 2}}, want: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got *Test

			require.NotPanics(t, func() { got = New(connection, tt.config...) })

			require.NotNil(t, got)
			require.Equal(t, tt.want, got.limit)
			require.Same(t, connection, got.connection)
			require.NotNil(t, got.utility)
		})
	}

	t.Run("nil connection is not checked", func(t *testing.T) {
		require.NotPanics(t, func() {
			got := New(nil)

			require.NotNil(t, got)
			require.Nil(t, got.connection)
		})
	})
}

func Test_Test_CloseContext_Unit(t *testing.T) {
	connection := &mockConnector{}
	instance := &Test{connection: connection}

	ctx := context.WithValue(context.Background(), ctxKey{}, "close")

	require.NoError(t, instance.CloseContext(ctx))
	require.Len(t, connection.closeCtx, 1)
	require.Same(t, ctx, connection.closeCtx[0])

	errClose := errors.New("close failed")
	connection.closeErr = errClose

	err := instance.CloseContext(context.Background())

	require.ErrorIs(t, err, errClose)
	require.Len(t, connection.closeCtx, 2)
}

type ctxKey struct{}

func Test_Test_MeasureLatencyContext_Unit(t *testing.T) {
	t.Run("no names", func(t *testing.T) {
		measurer := &mockMeasurer{}
		instance := &Test{limit: 1, utility: measurer, connection: &mockConnector{}}

		got, err := instance.MeasureLatencyContext(context.Background())

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "unusable name")
		require.Nil(t, got)
		require.Empty(t, measurer.calls())
	})

	t.Run("blank names are kept as failed results", func(t *testing.T) {
		measurer := &mockMeasurer{out: "200:0"}
		instance := &Test{limit: 5, utility: measurer, connection: &mockConnector{}}

		names := []string{"", " ", "\t", "\n", "  \t\n"}

		got, err := instance.MeasureLatencyContext(context.Background(), names...)

		require.NoError(t, err)
		require.Len(t, got, len(names))
		require.Empty(t, measurer.calls())

		var gotNames []string

		for _, result := range got {
			gotNames = append(gotNames, result.Name())

			require.Zero(t, result.Latency())
			require.ErrorIs(t, result.Error(), ErrInvalidInput)
			require.Contains(t, result.Error().Error(), "unusable target")
		}

		require.ElementsMatch(t, names, gotNames)
	})

	parseTests := []struct {
		name string
		out  string

		wantLatency time.Duration
		wantErrs    []error
		wantSub     string
	}{
		// Valid
		{name: "ok", out: "200:0.5", wantLatency: 500 * time.Millisecond},
		{name: "no content", out: "204:0"},
		{name: "code zero is a timeout", out: "0:3.5", wantLatency: 3500 * time.Millisecond, wantErrs: []error{ErrEmptyResult}, wantSub: "timed out"},
		{name: "unexpected code", out: "500:1.25", wantLatency: 1250 * time.Millisecond, wantErrs: []error{ErrEmptyResult}, wantSub: "unexpected failure"},

		// Invalid
		{name: "unparseable output", out: "not a latency", wantErrs: []error{ErrEmptyResult}, wantSub: "no latency received"},
		{name: "empty output", out: "", wantErrs: []error{ErrEmptyResult}, wantSub: "no latency received"},
		{name: "code without latency", out: "200:", wantErrs: []error{ErrEmptyResult}, wantSub: "no latency received"},
	}

	for _, tt := range parseTests {
		t.Run(tt.name, func(t *testing.T) {
			measurer := &mockMeasurer{out: tt.out}
			instance := &Test{limit: 1, utility: measurer, connection: &mockConnector{}}

			got, err := instance.MeasureLatencyContext(context.Background(), "node_a")

			require.NoError(t, err)
			require.Len(t, got, 1)
			require.Equal(t, "node_a", got[0].Name())
			require.Equal(t, tt.wantLatency, got[0].Latency())

			if len(tt.wantErrs) == 0 {
				require.NoError(t, got[0].Error())
			} else {
				require.Error(t, got[0].Error())
				requireOnly(t, got[0].Error(), tt.wantErrs...)
				require.Contains(t, got[0].Error().Error(), tt.wantSub)
			}

			require.Len(t, measurer.calls(), 1)
			require.Equal(t, "node_a", measurer.calls()[0].target)
		})
	}

	t.Run("measurer fails", func(t *testing.T) {
		errMeasure := errors.New("measuring failed")

		measurer := &mockMeasurer{err: errMeasure}
		instance := &Test{limit: 1, utility: measurer, connection: &mockConnector{}}

		got, err := instance.MeasureLatencyContext(context.Background(), "node_a")

		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Zero(t, got[0].Latency())
		require.ErrorIs(t, got[0].Error(), ErrMeasuringFailure)
		require.ErrorIs(t, got[0].Error(), errMeasure)
		requireOnly(t, got[0].Error(), ErrMeasuringFailure)
	})

	t.Run("results are matched by name", func(t *testing.T) {
		errMeasure := errors.New("measuring failed")

		measurer := &mockMeasurer{
			fn: func(ctx context.Context, target string) (string, error) {
				switch target {
				case "good":
					return "200:0.1", nil
				case "bad":
					return "", errMeasure
				default:
					return "garbage", nil
				}
			},
		}

		instance := &Test{limit: 2, utility: measurer, connection: &mockConnector{}}
		names := []string{"good", "bad", "broken"}

		got, err := instance.MeasureLatencyContext(context.Background(), names...)

		require.NoError(t, err)
		require.Len(t, got, len(names))

		byName := make(map[string]Result, len(got))

		for _, result := range got {
			byName[result.Name()] = result
		}

		require.Len(t, byName, len(names))
		require.NoError(t, byName["good"].Error())
		require.Equal(t, 100*time.Millisecond, byName["good"].Latency())
		require.ErrorIs(t, byName["bad"].Error(), ErrMeasuringFailure)
		require.ErrorIs(t, byName["broken"].Error(), ErrEmptyResult)
	})

	t.Run("duplicates are measured separately", func(t *testing.T) {
		measurer := &mockMeasurer{out: "200:0.2"}
		instance := &Test{limit: 2, utility: measurer, connection: &mockConnector{}}

		got, err := instance.MeasureLatencyContext(context.Background(), "node_a", "node_a")

		require.NoError(t, err)
		require.Len(t, got, 2)
		require.Len(t, measurer.calls(), 2)

		for _, result := range got {
			require.Equal(t, "node_a", result.Name())
			require.NoError(t, result.Error())
			require.Equal(t, 200*time.Millisecond, result.Latency())
		}
	})

	t.Run("context is passed to every measurement", func(t *testing.T) {
		measurer := &mockMeasurer{out: "200:0"}
		instance := &Test{limit: 2, utility: measurer, connection: &mockConnector{}}

		ctx := context.WithValue(context.Background(), ctxKey{}, "measure")

		_, err := instance.MeasureLatencyContext(ctx, "node_a", "node_b")

		require.NoError(t, err)
		require.Len(t, measurer.calls(), 2)

		for _, call := range measurer.calls() {
			require.Same(t, ctx, call.ctx)
		}
	})

	t.Run("input is not changed", func(t *testing.T) {
		measurer := &mockMeasurer{out: "200:0"}
		instance := &Test{limit: 2, utility: measurer, connection: &mockConnector{}}

		names := []string{"node_a", "node_b"}
		want := append([]string(nil), names...)

		_, err := instance.MeasureLatencyContext(context.Background(), names...)

		require.NoError(t, err)
		require.Equal(t, want, names)
	})
}

type blockingMeasurer struct {
	m sync.Mutex

	current int
	peak    int
	total   int

	started chan struct{}
	release chan struct{}
}

func (m *blockingMeasurer) LatencyURLContext(ctx context.Context, target string) (string, error) {
	m.m.Lock()

	m.current++
	m.total++

	if m.current > m.peak {
		m.peak = m.current
	}

	m.m.Unlock()

	m.started <- struct{}{}
	<-m.release

	m.m.Lock()
	m.current--
	m.m.Unlock()

	return "200:0.1", nil
}

func (m *blockingMeasurer) stats() (int, int) {
	m.m.Lock()
	defer m.m.Unlock()

	return m.peak, m.total
}

func Test_Test_MeasureLatencyContext_Limit_Unit(t *testing.T) {
	const limit = 2

	names := []string{"a", "b", "c", "d", "e"}

	measurer := &blockingMeasurer{
		started: make(chan struct{}, len(names)),
		release: make(chan struct{}),
	}

	instance := &Test{limit: limit, utility: measurer, connection: &mockConnector{}}

	var (
		got []Result
		err error
	)

	done := make(chan struct{})

	go func() {
		defer close(done)

		got, err = instance.MeasureLatencyContext(context.Background(), names...)
	}()

	for i := 0; i < limit; i++ {
		<-measurer.started
	}

	// The limiter keeps every other measurement from starting. The loop sends a
	// token before it starts a goroutine, so at this point nothing else can run.
	require.Equal(t, 0, len(measurer.started))

	close(measurer.release)
	<-done

	require.NoError(t, err)
	require.Len(t, got, len(names))

	peak, total := measurer.stats()
	require.Equal(t, limit, peak)
	require.Equal(t, len(names), total)
}

func Test_resultStore_Unit(t *testing.T) {
	t.Run("add and read", func(t *testing.T) {
		var store resultStore

		store.Add(Result{name: "a"})
		store.Add(Result{name: "b"})

		got := store.Result()

		require.Len(t, got, 2)
		require.Equal(t, "a", got[0].Name())
		require.Equal(t, "b", got[1].Name())
	})

	t.Run("result is a copy", func(t *testing.T) {
		var store resultStore

		store.Add(Result{name: "a"})

		got := store.Result()
		got[0] = Result{name: "changed"}

		require.Equal(t, "a", store.Result()[0].Name())
	})

	t.Run("concurrent adds", func(t *testing.T) {
		var (
			store resultStore
			wg    sync.WaitGroup
		)

		const count = 100

		for i := 0; i < count; i++ {
			wg.Add(1)

			go func(i int) {
				defer wg.Done()

				store.Add(Result{name: fmt.Sprintf("n%d", i)})
			}(i)
		}

		wg.Wait()

		require.Len(t, store.Result(), count)
	})
}

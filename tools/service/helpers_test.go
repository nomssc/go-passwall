package service

import (
	"context"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"passwallswitch/internal/pkg/go-openwrt/uci"
)

// requireShell skips the test where there is no sh to run the helper with.
func requireShell(t *testing.T) {
	t.Helper()

	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh is not available")
	}
}

// shellConnector answers every command with the same output. It is used to get
// real sections and preferences out of the parser, because their fields are
// private to the uci package.
type shellConnector struct {
	out string
}

func (c *shellConnector) CloseContext(ctx context.Context) error {
	return nil
}

func (c *shellConnector) Route() []string {
	return []string{"sh", "-c", `printf '%s' "$0"`, c.out}
}

func (c *shellConnector) PrepareRemote(arguments []string) []string {
	return append([]string(nil), arguments...)
}

func (c *shellConnector) ClearSymbols(value string) string {
	return value
}

func (c *shellConnector) Delimit() string {
	return "' '"
}

// testPoly builds a real Poly from the lines of a uci show output.
func testPoly(t *testing.T, lines ...string) uci.Poly {
	t.Helper()
	requireShell(t)

	client := uci.New("passwall2", &shellConnector{out: strings.Join(lines, "\n")})

	poly, err := client.ShowContext(context.Background())
	require.NoError(t, err)

	return poly
}

// testSections builds real sections from the lines of a uci show output.
func testSections(t *testing.T, lines ...string) []uci.Section {
	t.Helper()

	poly := testPoly(t, lines...)

	sections, ok := poly.Section()
	require.True(t, ok)

	return sections
}

func Test_toEntry_Unit(t *testing.T) {
	section := testSections(t,
		"passwall2.node_a=nodes",
		"passwall2.node_a.address='1.2.3.4'",
	)[0]

	t.Run("every section becomes an entry", func(t *testing.T) {
		got, ok := toEntry(section)

		require.True(t, ok)
		require.Equal(t, "node_a", got.Name())
		require.Equal(t, "nodes", got.Type())
	})

	t.Run("zero section is kept", func(t *testing.T) {
		got, ok := toEntry(uci.Section{})

		require.True(t, ok)
		require.Equal(t, Entry{}, got)
	})
}

func Test_toEntries_Unit(t *testing.T) {
	sections := testSections(t,
		"passwall2.node_a=nodes",
		"passwall2.node_a.address='1.2.3.4'",
		"passwall2.sub_a=subscribe_list",
		"passwall2.sub_a.url='https://example.com'",
	)

	t.Run("no sections", func(t *testing.T) {
		got, ok := toEntries(nil)

		require.False(t, ok)
		require.Nil(t, got)
	})

	t.Run("empty sections", func(t *testing.T) {
		got, ok := toEntries([]uci.Section{})

		require.False(t, ok)
		require.Nil(t, got)
	})

	t.Run("several sections", func(t *testing.T) {
		got, ok := toEntries(sections)

		require.True(t, ok)
		require.Len(t, got, 2)
		require.Equal(t, "node_a", got[0].Name())
		require.Equal(t, "nodes", got[0].Type())
		require.Equal(t, "sub_a", got[1].Name())
		require.Equal(t, "subscribe_list", got[1].Type())
	})

	t.Run("zero section is not skipped", func(t *testing.T) {
		got, ok := toEntries([]uci.Section{{}})

		require.True(t, ok)
		require.Equal(t, []Entry{{}}, got)
	})
}

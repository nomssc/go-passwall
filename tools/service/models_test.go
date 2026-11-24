package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Entry_Unit(t *testing.T) {
	sections := testSections(t,
		"passwall2.node_a=nodes",
		"passwall2.node_a.address='1.2.3.4'",
		"passwall2.node_a.port='443'",
		"passwall2.node_a.dns='8.8.8.8' '8.8.4.4'",
	)

	entries, ok := toEntries(sections)
	require.True(t, ok)
	require.Len(t, entries, 1)

	entry := entries[0]

	t.Run("name and type", func(t *testing.T) {
		require.Equal(t, "node_a", entry.Name())
		require.Equal(t, "nodes", entry.Type())
	})

	t.Run("all options", func(t *testing.T) {
		got, ok := entry.Option()

		require.True(t, ok)
		require.Len(t, got, 3)
		require.Equal(t, "address", got[0].Name())
		require.Equal(t, []string{"1.2.3.4"}, got[0].Value())
		require.Equal(t, "port", got[1].Name())
		require.Equal(t, []string{"443"}, got[1].Value())
		require.Equal(t, "dns", got[2].Name())
		require.Equal(t, []string{"8.8.8.8", "8.8.4.4"}, got[2].Value())
	})

	t.Run("one option", func(t *testing.T) {
		got, ok := entry.Option("address")

		require.True(t, ok)
		require.Len(t, got, 1)
		require.Equal(t, "address", got[0].Name())
		require.Equal(t, []string{"1.2.3.4"}, got[0].Value())
	})

	t.Run("one list option", func(t *testing.T) {
		got, ok := entry.Option("dns")

		require.True(t, ok)
		require.Len(t, got, 1)
		require.Equal(t, []string{"8.8.8.8", "8.8.4.4"}, got[0].Value())
	})

	t.Run("missing option", func(t *testing.T) {
		got, ok := entry.Option("missing")

		require.False(t, ok)
		require.Nil(t, got)
	})

	t.Run("blank option name", func(t *testing.T) {
		for _, name := range []string{"", " ", "\t\n"} {
			got, ok := entry.Option(name)

			require.False(t, ok, "name %q", name)
			require.Nil(t, got)
		}
	})

	t.Run("several option names", func(t *testing.T) {
		got, ok := entry.Option("address", "port")

		require.False(t, ok)
		require.Nil(t, got)
	})

	t.Run("zero entry", func(t *testing.T) {
		var zero Entry

		require.Equal(t, "", zero.Name())
		require.Equal(t, "", zero.Type())

		all, ok := zero.Option()

		require.True(t, ok)
		require.Empty(t, all)

		one, ok := zero.Option("address")

		require.False(t, ok)
		require.Nil(t, one)
	})
}

func Test_Preference_Unit(t *testing.T) {
	sections := testSections(t,
		"passwall2.node_a=nodes",
		"passwall2.node_a.dns='8.8.8.8' '8.8.4.4'",
	)

	entries, ok := toEntries(sections)
	require.True(t, ok)

	preferences, ok := entries[0].Option("dns")
	require.True(t, ok)
	require.Len(t, preferences, 1)

	preference := preferences[0]

	t.Run("name", func(t *testing.T) {
		require.Equal(t, "dns", preference.Name())
	})

	t.Run("value", func(t *testing.T) {
		require.Equal(t, []string{"8.8.8.8", "8.8.4.4"}, preference.Value())
	})

	t.Run("value is a copy", func(t *testing.T) {
		got := preference.Value()
		got[0] = "changed"
		got = append(got, "also changed")

		again := preference.Value()

		require.Equal(t, []string{"8.8.8.8", "8.8.4.4"}, again)
	})

	t.Run("zero preference", func(t *testing.T) {
		var zero Preference

		require.Equal(t, "", zero.Name())
		require.Nil(t, zero.Value())
	})
}

func Test_toEntries_Order_Unit(t *testing.T) {
	sections := testSections(t,
		"passwall2.node_b=nodes",
		"passwall2.node_b.address='5.6.7.8'",
		"passwall2.node_a=nodes",
		"passwall2.node_a.address='1.2.3.4'",
	)

	entries, ok := toEntries(sections)
	require.True(t, ok)
	require.Len(t, entries, 2)

	require.Equal(t, "node_b", entries[0].Name())
	require.Equal(t, "node_a", entries[1].Name())
}

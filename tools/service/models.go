package service

import (
	"passwallswitch/internal/pkg/go-openwrt/uci"
	"slices"
	"strings"
)

type Preference struct {
	data uci.Option
}

func (p Preference) Name() string {
	return p.data.Name()
}

func (p Preference) Value() []string {
	return slices.Clone(p.data.Value())
}

type Entry struct {
	data uci.Section
}

func (e Entry) Name() string {
	return e.data.Name()
}

func (e Entry) Type() string {
	return e.data.Type()
}

func (e Entry) Option(name ...string) ([]Preference, bool) {
	switch len(name) {
	case 0:
		options, _ := e.data.Option()

		preferences := make([]Preference, 0, len(options))

		for _, option := range options {
			preferences = append(preferences, Preference{data: option})
		}

		return preferences, true
	case 1:
		var n string

		for _, n = range name {
			if strings.TrimSpace(n) == "" {
				return nil, false
			}
		}

		var preference Preference
		var found bool

		options, _ := e.data.Option()

		for _, option := range options {
			if option.Name() == n {
				preference = Preference{data: option}
				found = true

				break
			}
		}

		if !found {
			return nil, false
		}

		return []Preference{preference}, true
	default:
		return nil, false
	}
}

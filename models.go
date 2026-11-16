package gopasswall

import (
	"passwallswitch/internal/pkg/go-openwrt/uci"
	"strings"
)

type Option struct {
	o uci.Option
}

func (o Option) Name() string {
	return o.o.Name()
}

func (o Option) Values() []string {
	return o.o.Values()
}

func (o Option) Value(i int) (string, bool) {
	if i < 0 || i >= len(o.Values()) {
		return "", false
	}

	return o.o.Value(i)
}

type Node struct {
	c uci.Component
}

func (n Node) ID() string {
	return n.c.Name()
}

func (n Node) Options() []Option {
	options := n.c.Options()

	opts := make([]Option, 0, len(options))

	for _, option := range options {
		opts = append(opts, Option{o: option})
	}

	return opts
}

func (n Node) Option(name string) (Option, bool) {
	if strings.TrimSpace(name) == "" {
		return Option{}, false
	}

	option, ok := n.c.Option(name)
	if !ok {
		return Option{}, false
	}

	return Option{o: option}, true
}

package gopasswall

import (
	"errors"
	"passwallswitch/internal/pkg/go-openwrt/uci"
)

var (
	ErrInvalidEmptyOrigin    = errors.New("invalid empty origin")
	ErrInvalidNilDestination = errors.New("invalid nil destination")
)

func toNodes(components []uci.Component, to *[]Node) error {
	if len(components) == 0 {
		return ErrInvalidEmptyOrigin
	}
	if to == nil {
		return ErrInvalidNilDestination
	}

	*to = []Node{}

	for _, component := range components {
		*to = append(*to, Node{c: component})
	}

	return nil
}

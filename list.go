package gopasswall

import (
	"context"

	passwallapp "github.com/nomssc/go-passwall/tools/app"
)

// List represents a list option in a Passwall2 UCI section.
type List struct {
	list *passwallapp.List
}

// Get returns the values of the list option.
func (l *List) Get() ([]string, error) {
	return l.GetContext(context.Background())
}

// Delete removes the list option.
func (l *List) Delete() error {
	return l.DeleteContext(context.Background())
}

// AddList appends value to the list option.
func (l *List) AddList(value string) error {
	return l.AddListContext(context.Background(), value)
}

// DeleteList removes value from the list option.
func (l *List) DeleteList(value string) error {
	return l.DeleteListContext(context.Background(), value)
}

// GetContext returns the values of the list option.
func (l *List) GetContext(ctx context.Context) ([]string, error) {
	return l.list.GetContext(ctx)
}

// DeleteContext removes the list option.
func (l *List) DeleteContext(ctx context.Context) error {
	return l.list.DeleteContext(ctx)
}

// AddListContext appends value to the list option.
func (l *List) AddListContext(ctx context.Context, value string) error {
	return l.list.AddListContext(ctx, value)
}

// DeleteListContext removes value from the list option.
func (l *List) DeleteListContext(ctx context.Context, value string) error {
	return l.list.DeleteListContext(ctx, value)
}

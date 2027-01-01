package app

import "context"

// List represents a list option in a Passwall2 UCI section.
type List struct {
	path []string

	config Configuerer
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
	return l.config.GetContext(ctx, l.path...)
}

// DeleteContext removes the list option.
func (l *List) DeleteContext(ctx context.Context) error {
	return l.config.DeleteContext(ctx, l.path...)
}

// AddListContext appends value to the list option.
func (l *List) AddListContext(ctx context.Context, value string) error {
	return l.config.AddListContext(ctx, value, l.path...)
}

// DeleteListContext removes value from the list option.
func (l *List) DeleteListContext(ctx context.Context, value string) error {
	return l.config.DeleteListContext(ctx, value, l.path...)
}

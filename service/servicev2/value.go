package servicev2

import "context"

// Value represents a single option in a Passwall2 UCI section.
type Value struct {
	gouci Configuerer

	path []string
}

// Get returns the value of the option.
func (v *Value) Get() (string, error) {
	return v.GetContext(context.Background())
}

// Set sets the option value.
func (v *Value) Set(value string) error {
	return v.SetContext(context.Background(), value)
}

// Delete removes the option.
func (v *Value) Delete() error {
	return v.DeleteContext(context.Background())
}

// GetContext returns the value of the option.
func (v *Value) GetContext(ctx context.Context) (string, error) {
	return "", nil
}

// SetContext sets the option value.
func (v *Value) SetContext(ctx context.Context, value string) error {
	return nil
}

// DeleteContext removes the option.
func (v *Value) DeleteContext(ctx context.Context) error {
	return nil
}

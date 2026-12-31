package servicev2

import "context"

// SubscriptionList provides access to the Passwall2 "subscribe_list"
// configuration section.
type SubscriptionList struct {
	gouci Configuerer
}

// SubscriptionList returns a handle for the Passwall2 "subscribe_list"
// configuration section.
func (u *UCI) SubscriptionList() *SubscriptionList {
	return &SubscriptionList{gouci: u.gouci}
}

// All returns every subscription defined in the "subscribe_list" section.
func (s *SubscriptionList) All() ([]*Subscription, error) {
	return s.AllContext(context.Background())
}

// Single returns the subscription with the given ID from the "subscribe_list"
// section.
func (s *SubscriptionList) Single(id string) ([]*Subscription, error) {
	return s.SingleContext(context.Background(), id)
}

// AllContext returns every subscription defined in the "subscribe_list"
// section.
func (s *SubscriptionList) AllContext(ctx context.Context) ([]*Subscription, error) {
	return nil, nil
}

// SingleContext returns the subscription with the given ID from the
// "subscribe_list" section.
func (s *SubscriptionList) SingleContext(ctx context.Context, id string) ([]*Subscription, error) {
	return nil, nil
}

// Subscription represents a single entry in the Passwall2 "subscribe_list"
// configuration section.
type Subscription struct {
	gouci Configuerer

	id string
}

// GetID returns the subscription's UCI section ID.
func (s *Subscription) ID() string {
	return s.id
}

// Name returns the handle for the subscription's "remark" option.
func (s *Subscription) Name() *Value {
	return &Value{gouci: s.gouci, path: []string{s.id, "remark"}}
}

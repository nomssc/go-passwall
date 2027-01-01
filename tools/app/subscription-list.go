package app

import (
	"context"
	"fmt"
)

// SubscriptionList provides access to the Passwall2 "subscribe_list"
// configuration section.
type SubscriptionList struct {
	config Configuerer
}

// SubscriptionList returns a handle for the Passwall2 "subscribe_list"
// configuration section.
func (u *UCI) SubscriptionList() *SubscriptionList {
	return &SubscriptionList{config: u.config}
}

// All returns every subscription defined in the "subscribe_list" section.
func (s *SubscriptionList) All() ([]*Subscription, error) {
	return s.AllContext(context.Background())
}

// Single returns the subscription with the given ID from the "subscribe_list"
// section.
func (s *SubscriptionList) Single(id string) (*Subscription, error) {
	return s.SingleContext(context.Background(), id)
}

// AllContext returns every subscription defined in the "subscribe_list"
// section.
func (s *SubscriptionList) AllContext(ctx context.Context) ([]*Subscription, error) {
	config, err := s.config.ShowContext(ctx)
	if err != nil {
		return nil, err
	}

	sections, ok := config.FilterByType("subscribe_list")
	if !ok {
		return nil, fmt.Errorf("%s: %w", module, ErrContentsDamaged)
	}

	subscriptions := make([]*Subscription, 0, len(sections))

	for _, section := range sections {
		subscriptions = append(subscriptions, &Subscription{
			gouci: s.config,

			id: section.ID(),
		})
	}

	return subscriptions, nil
}

// SingleContext returns the subscription with the given ID from the
// "subscribe_list" section.
func (s *SubscriptionList) SingleContext(ctx context.Context, id string) (*Subscription, error) {
	config, err := s.config.ShowContext(ctx, id)
	if err != nil {
		return nil, err
	}

	section, ok := config.Section(id)
	if !ok || section.Type() != "subscribe_list" {
		return nil, fmt.Errorf("%s: %w", module, ErrContentsDamaged)
	}

	return &Subscription{
		gouci: s.config,

		id: section.ID(),
	}, nil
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
	return &Value{
		config: s.gouci,

		path: []string{s.id, "remark"},
	}
}

package gopasswall

import (
	"context"
	"fmt"

	passwallapp "github.com/nomssc/go-passwall/tools/app"
)

// Updater refreshes subscriptions.
type Updater interface {
	// RefreshContext refreshes the subscription with the given ID.
	UpdateContext(ctx context.Context, id string) error
}

// SubscriptionList provides access to the Passwall2 "subscribe_list"
// configuration section and produces subscriptions extended with refresh
// capability.
type SubscriptionList struct {
	list *passwallapp.SubscriptionList

	update Updater
}

// All returns every subscription defined in the "subscribe_list" section.
func (s *SubscriptionList) All() ([]*Subscription, error) {
	return s.AllContext(context.Background())
}

// Single returns the subscription with the given ID from the
// "subscribe_list" section.
func (s *SubscriptionList) Single(id string) (*Subscription, error) {
	return s.SingleContext(context.Background(), id)
}

// AllContext returns every subscription defined in the "subscribe_list"
// section.
func (s *SubscriptionList) AllContext(ctx context.Context) ([]*Subscription, error) {
	subscriptions, err := s.list.AllContext(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]*Subscription, 0, len(subscriptions))

	for _, subscription := range subscriptions {
		out = append(out, &Subscription{
			id:           subscription.ID(),
			subscription: subscription,

			update: s.update,
		})
	}

	return out, nil
}

// SingleContext returns the subscription with the given ID from the
// "subscribe_list" section.
func (s *SubscriptionList) SingleContext(ctx context.Context, id string) (*Subscription, error) {
	subscription, err := s.list.SingleContext(ctx, id)
	if err != nil {
		return nil, err
	}

	return &Subscription{
		id:           subscription.ID(),
		subscription: subscription,

		update: s.update,
	}, nil
}

// Subscription is a Passwall2 subscription extended with refresh capability.
type Subscription struct {
	id           string
	subscription *passwallapp.Subscription

	update Updater
}

// ID returns the subscription's UCI section ID.
func (s *Subscription) ID() string {
	return s.id
}

// Name returns the handle for the subscription's "remark" option.
func (s *Subscription) Name() *Value {
	if s.subscription == nil {
		return nil
	}

	return &Value{value: s.subscription.Name()}
}

// Update is a no Context variation of [Subscription.UpdateContext].
func (s *Subscription) Update() error {
	return s.UpdateContext(context.Background())
}

// RefreshContext refreshes the subscription.
func (s *Subscription) UpdateContext(ctx context.Context) error {
	if s.update == nil {
		return fmt.Errorf("%s: updater is not configured", module)
	}

	if s.id == "" {
		return fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
	}

	return s.update.UpdateContext(ctx, s.id)
}

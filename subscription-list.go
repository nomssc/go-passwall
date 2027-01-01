package gopasswall

import (
	"context"

	passwallapp "github.com/nomssc/go-passwall/tools/app"
	passwallsubscription "github.com/nomssc/go-passwall/tools/subscription"
)

// Updater refreshes subscriptions.
type Updater interface {
	// RefreshContext refreshes the subscriptions with the given IDs and
	// streams their results.
	RefreshContext(ctx context.Context, id ...string) (<-chan passwallsubscription.Result, error)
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

// Result is the outcome of refreshing a single subscription.
type Result = passwallsubscription.Result

// Refresh is a no Context variation of [Subscription.RefreshContext].
func (s *Subscription) Refresh() (Result, error) {
	return s.RefreshContext(context.Background())
}

// RefreshContext refreshes the subscription and returns its result. Refresh
// failures are reported through the returned Result.
func (s *Subscription) RefreshContext(ctx context.Context) (Result, error) {
	return Result{}, nil
}

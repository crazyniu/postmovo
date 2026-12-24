package postmovobilling

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/testdb"
)

func TestVolumeRates(t *testing.T) {
	t.Parallel()
	for channels, want := range map[int][]int{
		1: {1, 0, 0, 0}, 10: {10, 0, 0, 0}, 12: {10, 2, 0, 0}, 30: {10, 15, 5, 0}, 51: {10, 15, 25, 1}, 1000: {10, 15, 25, 950},
	} {
		got := tierQuantities(postmovoplans.Team, channels)
		require.Equal(t, want, got, "%d channels", channels)
		quantities := map[int]int{}
		for tier, quantity := range got {
			quantities[tier] = quantity
		}
		require.Equal(t, channels, channelsOf(postmovoplans.Team, quantities))
	}
	// Somebody who lowers the first rate in the checkout does not get the
	// cheap channels behind it.
	require.Equal(t, 1, channelsOf(postmovoplans.Team, map[int]int{0: 1, 1: 15, 2: 25, 3: 900}))
}

// fakePaddle answers with Paddle's documented response shapes.
type fakePaddle struct {
	sync.Mutex
	t             *testing.T
	subscriptions map[string]map[string]any
	transactions  map[string]map[string]any
	requests      map[string]map[string]any
	declined      bool
	changes       int
}

// touch gives a changed subscription a later updated_at, as Paddle does.
func (f *fakePaddle) touch(subscription map[string]any) {
	f.changes++
	subscription["updated_at"] = time.Date(2026, 12, 24, 10, f.changes, 0, 0, time.UTC).Format(time.RFC3339)
}

func (f *fakePaddle) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.Lock()
	defer f.Unlock()
	call := r.Method + " " + r.URL.Path
	body := map[string]any{}
	if raw, _ := io.ReadAll(r.Body); len(raw) > 0 {
		require.NoError(f.t, json.Unmarshal(raw, &body))
	}
	f.requests[call] = body
	reply := func(status int, payload map[string]any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		require.NoError(f.t, json.NewEncoder(w).Encode(payload))
	}
	subscription := f.subscriptions[r.PathValue("id")]
	switch r.Pattern {
	case "GET /prices":
		prices := make([]any, 0, 16)
		for _, plan := range []string{"essentials", "team"} {
			for _, cycle := range []string{"monthly", "yearly"} {
				for tier := range 4 {
					prices = append(prices, price(plan, cycle, tier))
				}
			}
		}
		reply(http.StatusOK, map[string]any{"data": prices, "meta": map[string]any{"pagination": map[string]any{"per_page": 200, "has_more": false}}})
	case "POST /transactions":
		reply(http.StatusCreated, map[string]any{"data": map[string]any{"id": "txn_new", "status": "draft"}})
	case "GET /transactions/{id}":
		reply(http.StatusOK, map[string]any{"data": f.transactions[r.PathValue("id")]})
	case "GET /subscriptions/{id}":
		reply(http.StatusOK, map[string]any{"data": subscription})
	case "PATCH /subscriptions/{id}":
		if f.declined {
			reply(http.StatusBadRequest, map[string]any{"error": map[string]any{"type": "request_error", "code": "subscription_payment_declined", "detail": "declined"}})
			return
		}
		if _, changed := body["scheduled_change"]; changed {
			subscription["scheduled_change"] = nil
		}
		if items, ok := body["items"].([]any); ok {
			next := make([]any, 0, len(items))
			for _, item := range items {
				entry := item.(map[string]any)
				tier, rest, _ := strings.Cut(strings.TrimPrefix(entry["price_id"].(string), "pri_"), "_")
				plan, cycle, _ := strings.Cut(rest, "-")
				number, err := strconv.Atoi(tier)
				require.NoError(f.t, err)
				next = append(next, map[string]any{"quantity": entry["quantity"], "recurring": true, "price": price(plan, cycle, number)})
			}
			subscription["items"] = next
		}
		f.touch(subscription)
		reply(http.StatusOK, map[string]any{"data": subscription})
	case "POST /subscriptions/{id}/cancel":
		if body["effective_from"] == "immediately" {
			subscription["status"] = "canceled"
		} else {
			subscription["scheduled_change"] = map[string]any{"action": "cancel", "effective_at": "2027-01-23T10:00:00Z"}
		}
		f.touch(subscription)
		reply(http.StatusOK, map[string]any{"data": subscription})
	default:
		f.t.Errorf("unexpected Paddle call %s", call)
		w.WriteHeader(http.StatusNotFound)
	}
}

func price(plan, cycle string, tier int) map[string]any {
	return map[string]any{
		"id": fmt.Sprintf("pri_%d_%s-%s", tier, plan, cycle), "status": "active",
		"custom_data": map[string]any{"postmovo_price": fmt.Sprintf("%s:%s:%d", plan, cycle, tier)},
	}
}

func subscription(id, status, updatedAt string, items ...any) map[string]any {
	return map[string]any{
		"id": id, "status": status, "customer_id": "ctm_1", "updated_at": updatedAt, "next_billed_at": "2027-01-23T10:00:00Z",
		"custom_data": map[string]any{"organization_id": "org-1"}, "scheduled_change": nil, "items": items,
	}
}

func item(plan, cycle string, tier, quantity int) map[string]any {
	return map[string]any{"quantity": quantity, "recurring": true, "price": price(plan, cycle, tier)}
}

const webhookSecret = "webhook-secret"

func newSellingInstance(t *testing.T) (*Service, *postmovoplans.Service, *fakePaddle, *bun.DB) {
	t.Helper()
	db := testdb.New(t)
	for _, row := range []any{
		&models.User{ID: "owner", Email: "owner@example.com", PasswordHash: "hash"},
		&models.Organization{ID: "org-1", Name: "One", CreatedByID: "owner"},
		&models.Organization{ID: "org-2", Name: "Two", CreatedByID: "owner"},
	} {
		_, err := db.NewInsert().Model(row).Exec(t.Context())
		require.NoError(t, err)
	}
	fake := &fakePaddle{t: t, subscriptions: map[string]map[string]any{}, transactions: map[string]map[string]any{}, requests: map[string]map[string]any{}}
	mux := http.NewServeMux()
	for _, pattern := range []string{
		"GET /prices", "POST /transactions", "GET /transactions/{id}", "GET /subscriptions/{id}",
		"PATCH /subscriptions/{id}", "POST /subscriptions/{id}/cancel",
	} {
		mux.Handle(pattern, fake)
	}
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	plans := postmovoplans.NewService(db)
	service, err := NewService(plans, Config{APIKey: "key", APIBaseURL: server.URL, Environment: "sandbox", ClientToken: "test_token", WebhookSecret: webhookSecret})
	require.NoError(t, err)
	return service, plans, fake, db
}

func signed(body string) string {
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	mac := hmac.New(sha256.New, []byte(webhookSecret))
	_, _ = mac.Write([]byte(timestamp + ":" + body))
	return "ts=" + timestamp + ";h1=" + hex.EncodeToString(mac.Sum(nil))
}

func TestSubscriptionWebhooksDecideThePlan(t *testing.T) {
	t.Parallel()
	service, plans, fake, db := newSellingInstance(t)
	ctx := t.Context()
	standing := func() postmovoplans.Standing {
		t.Helper()
		current, err := plans.Standing(ctx, "org-1")
		require.NoError(t, err)
		return current
	}
	event := `{"event_type":"subscription.updated","data":{"id":"sub_1"}}`
	deliver := func() { t.Helper(); require.NoError(t, service.HandleWebhook(ctx, []byte(event), signed(event))) }

	fake.subscriptions["sub_1"] = subscription("sub_1", "active", "2026-12-23T10:00:00Z", item("team", "yearly", 0, 10), item("team", "yearly", 1, 2))
	require.ErrorIs(t, service.HandleWebhook(ctx, []byte(event), signed("something else")), ErrInvalidWebhook)
	require.Equal(t, postmovoplans.Free, standing().Plan, "an unsigned event changes nothing")

	deliver()
	require.Equal(t, postmovoplans.Team, standing().Plan)
	require.Equal(t, 12, standing().PaidChannels)
	require.Equal(t, "yearly", standing().BillingCycle)
	renewing, err := postmovoplans.RenewingSubscription(ctx, db, "org-1")
	require.NoError(t, err)
	require.True(t, renewing)

	// An older answer that arrives late changes nothing.
	fake.subscriptions["sub_1"] = subscription("sub_1", "active", "2026-12-23T09:00:00Z", item("essentials", "monthly", 0, 1))
	deliver()
	require.Equal(t, postmovoplans.Team, standing().Plan)

	// Paddle retries a failed payment; the plan stays meanwhile.
	fake.subscriptions["sub_1"] = subscription("sub_1", "past_due", "2026-12-23T11:00:00Z", item("team", "yearly", 0, 10), item("team", "yearly", 1, 2))
	deliver()
	require.Equal(t, postmovoplans.Team, standing().Plan)
	require.True(t, standing().Subscription.PastDue())

	fake.subscriptions["sub_1"] = subscription("sub_1", "canceled", "2026-12-23T12:00:00Z", item("team", "yearly", 0, 10), item("team", "yearly", 1, 2))
	deliver()
	require.Equal(t, postmovoplans.Free, standing().Plan)
}

func TestCheckoutSellsOneSubscription(t *testing.T) {
	t.Parallel()
	service, plans, fake, _ := newSellingInstance(t)
	ctx := t.Context()
	order := Order{Plan: postmovoplans.Essentials, Channels: 12, Cycle: "monthly"}

	transactionID, err := service.StartCheckout(ctx, "org-1", order)
	require.NoError(t, err)
	require.Equal(t, "txn_new", transactionID)
	require.Equal(t, map[string]any{
		"items": []any{
			map[string]any{"price_id": "pri_0_essentials-monthly", "quantity": float64(10)},
			map[string]any{"price_id": "pri_1_essentials-monthly", "quantity": float64(2)},
		},
		"custom_data": map[string]any{"organization_id": "org-1"},
	}, fake.requests["POST /transactions"])

	fake.subscriptions["sub_1"] = subscription("sub_1", "active", "2026-12-23T10:00:00Z", item("essentials", "monthly", 0, 10), item("essentials", "monthly", 1, 2))
	fake.transactions["txn_new"] = map[string]any{"id": "txn_new", "subscription_id": "sub_1", "custom_data": map[string]any{"organization_id": "org-1"}}
	refusal := (*CustomerError)(nil)
	require.ErrorAs(t, service.ConfirmCheckout(ctx, "org-2", "txn_new"), &refusal, "another organization's payment")
	require.NoError(t, service.ConfirmCheckout(ctx, "org-1", "txn_new"))
	standing, err := plans.Standing(ctx, "org-1")
	require.NoError(t, err)
	require.Equal(t, postmovoplans.Essentials, standing.Plan)
	require.Equal(t, 12, standing.PaidChannels)

	_, err = service.StartCheckout(ctx, "org-1", order)
	require.ErrorAs(t, err, &refusal, "one subscription per organization")

	// A second checkout that was already open is paid too: it ends at once.
	fake.subscriptions["sub_2"] = subscription("sub_2", "active", "2026-12-23T10:05:00Z", item("team", "monthly", 0, 1))
	require.NoError(t, service.Sync(ctx, "sub_2"))
	require.Equal(t, map[string]any{"effective_from": "immediately"}, fake.requests["POST /subscriptions/sub_2/cancel"])
	require.NoError(t, service.Sync(ctx, "sub_2"))
	standing, err = plans.Standing(ctx, "org-1")
	require.NoError(t, err)
	require.Equal(t, "sub_1", standing.Subscription.ID)
	require.Equal(t, postmovoplans.Essentials, standing.Plan)
}

func TestChangeCancelAndKeep(t *testing.T) {
	t.Parallel()
	service, plans, fake, _ := newSellingInstance(t)
	ctx := t.Context()
	fake.subscriptions["sub_1"] = subscription("sub_1", "active", "2026-12-23T10:00:00Z", item("essentials", "monthly", 0, 3))
	require.NoError(t, service.Sync(ctx, "sub_1"))
	order := Order{Plan: postmovoplans.Team, Channels: 4, Cycle: "monthly"}

	refusal := (*CustomerError)(nil)
	fake.declined = true
	require.ErrorAs(t, service.ChangePlan(ctx, "org-1", order), &refusal)
	require.Equal(t, http.StatusPaymentRequired, refusal.Status)
	fake.declined = false
	standing, err := plans.Standing(ctx, "org-1")
	require.NoError(t, err)
	require.Equal(t, postmovoplans.Essentials, standing.Plan, "a declined payment changes nothing")

	require.NoError(t, service.ChangePlan(ctx, "org-1", order))
	require.Equal(t, "prorated_immediately", fake.requests["PATCH /subscriptions/sub_1"]["proration_billing_mode"])
	standing, err = plans.Standing(ctx, "org-1")
	require.NoError(t, err)
	require.Equal(t, postmovoplans.Team, standing.Plan)
	require.Equal(t, 4, standing.PaidChannels)

	require.NoError(t, service.Cancel(ctx, "org-1"))
	standing, err = plans.Standing(ctx, "org-1")
	require.NoError(t, err)
	require.Equal(t, postmovoplans.Team, standing.Plan, "the paid period is used up first")
	require.Equal(t, time.Date(2027, 1, 23, 10, 0, 0, 0, time.UTC), standing.Subscription.EndsAt.UTC())
	require.ErrorAs(t, service.ChangePlan(ctx, "org-1", Order{Plan: postmovoplans.Team, Channels: 5, Cycle: "monthly"}), &refusal)

	require.NoError(t, service.Keep(ctx, "org-1"))
	standing, err = plans.Standing(ctx, "org-1")
	require.NoError(t, err)
	require.True(t, standing.Subscription.EndsAt.IsZero())
}

func TestAPlanBoughtInThePhoneAppIsNotSoldAgain(t *testing.T) {
	t.Parallel()
	service, plans, fake, db := newSellingInstance(t)
	ctx := t.Context()
	bought := postmovoplans.Subscription{
		Store: postmovoplans.StoreAppStore, ID: "2000000123", Status: "active",
		UpdatedAt: time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC), RenewsAt: time.Date(2027, 1, 24, 10, 0, 0, 0, time.UTC),
	}
	require.NoError(t, plans.ApplySubscription(ctx, "org-1", bought, postmovoplans.Essentials, 4, "monthly"))
	order := Order{Plan: postmovoplans.Team, Channels: 4, Cycle: "monthly"}

	refusal := (*CustomerError)(nil)
	_, err := service.StartCheckout(ctx, "org-1", order)
	require.ErrorAs(t, err, &refusal)
	require.Contains(t, refusal.Message, "iPhone app")
	require.NotContains(t, fake.requests, "POST /transactions")
	for name, change := range map[string]func() error{
		"change": func() error { return service.ChangePlan(ctx, "org-1", order) },
		"cancel": func() error { return service.Cancel(ctx, "org-1") },
	} {
		refusal = nil
		require.ErrorAs(t, change(), &refusal, name)
		require.Contains(t, refusal.Message, "App Store", name)
	}
	invoices, err := service.Invoices(ctx, "org-1")
	require.NoError(t, err)
	require.Empty(t, invoices)

	// A web checkout that was already open is paid too: it ends at once.
	fake.subscriptions["sub_1"] = subscription("sub_1", "active", "2026-12-24T10:05:00Z", item("team", "monthly", 0, 1))
	require.NoError(t, service.Sync(ctx, "sub_1"))
	require.Equal(t, map[string]any{"effective_from": "immediately"}, fake.requests["POST /subscriptions/sub_1/cancel"])
	standing, err := plans.Standing(ctx, "org-1")
	require.NoError(t, err)
	require.Equal(t, postmovoplans.Essentials, standing.Plan)
	require.Equal(t, "2000000123", standing.Subscription.ID)
	renewing, err := postmovoplans.RenewingSubscription(ctx, db, "org-1")
	require.NoError(t, err)
	require.False(t, renewing, "the person cancels it at Apple; the account can be deleted before")

	// Once it has ended, the web sells again.
	bought.Status, bought.UpdatedAt = "expired", bought.UpdatedAt.Add(time.Hour)
	require.NoError(t, plans.ApplySubscription(ctx, "org-1", bought, postmovoplans.Essentials, 4, "monthly"))
	_, err = service.StartCheckout(ctx, "org-1", order)
	require.NoError(t, err)
	fake.subscriptions["sub_2"] = subscription("sub_2", "active", "2026-12-24T12:00:00Z", item("team", "monthly", 0, 4))
	require.NoError(t, service.Sync(ctx, "sub_2"))
	standing, err = plans.Standing(ctx, "org-1")
	require.NoError(t, err)
	require.Equal(t, postmovoplans.Team, standing.Plan)
	require.Equal(t, postmovoplans.StorePaddle, standing.Subscription.Store)
}

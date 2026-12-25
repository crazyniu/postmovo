package postmovobilling

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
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

// fakePaddle answers with Paddle's documented response shapes.
type fakePaddle struct {
	sync.Mutex
	t             *testing.T
	subscriptions map[string]map[string]any
	transactions  map[string]map[string]any
	requests      map[string]map[string]any
	// charges are the one-time payments, newest first.
	charges  []any
	declined bool
	// charged runs when a charge was taken, before anybody can ask for it.
	charged func(id string)
	// silent leaves a charge without an answer.
	silent  bool
	changes int
}

var declinedPayment = map[string]any{"error": map[string]any{"type": "request_error", "code": "subscription_payment_declined", "detail": "declined"}}

func listed(entries ...any) map[string]any {
	return map[string]any{"data": entries, "meta": map[string]any{"pagination": map[string]any{"per_page": 200, "has_more": false}}}
}

func transaction(id, status, key string) map[string]any {
	return map[string]any{
		"id": id, "status": status, "subscription_id": "sub_1", "customer_id": "ctm_1", "custom_data": map[string]any{"organization_id": "org-1"}, "items": []any{item(key)},
	}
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
		prices := make([]any, 0, 12)
		for _, plan := range []string{"essentials", "team", "agency"} {
			for _, cycle := range []string{"monthly", "yearly"} {
				prices = append(prices, price(plan+":"+cycle), price(plan+":"+cycle+":trial"))
			}
		}
		reply(http.StatusOK, listed(append(prices, price("x_links"))...))
	case "POST /transactions":
		reply(http.StatusCreated, map[string]any{"data": map[string]any{"id": "txn_new", "status": "draft"}})
	case "GET /transactions":
		query := r.URL.Query()
		reply(http.StatusOK, listed(slices.DeleteFunc(slices.Clone(f.charges), func(entry any) bool {
			payment := entry.(map[string]any)
			return slices.ContainsFunc([]string{"customer_id", "subscription_id"}, func(field string) bool {
				return query.Has(field) && query.Get(field) != payment[field]
			})
		})...))
	case "POST /subscriptions/{id}/charge/preview":
		reply(http.StatusOK, map[string]any{"data": map[string]any{"currency_code": "USD", "immediate_transaction": map[string]any{
			"details": map[string]any{"totals": map[string]any{"subtotal": "1000", "tax": "50", "grand_total": "1050"}},
		}}})
	case "POST /subscriptions/{id}/charge":
		if f.declined {
			reply(http.StatusBadRequest, declinedPayment)
			return
		}
		if f.silent {
			w.WriteHeader(http.StatusGatewayTimeout)
			return
		}
		require.Equal(f.t, map[string]any{
			"effective_from": "immediately", "on_payment_failure": "prevent_change",
			"items": []any{map[string]any{"price_id": "pri_x_links", "quantity": float64(1)}},
		}, body)
		charge := transaction(fmt.Sprintf("txn_charge%d", len(f.charges)+1), "billed", "x_links")
		charge["payments"] = []any{map[string]any{"status": "captured"}}
		f.transactions[charge["id"].(string)] = charge
		f.charges = append([]any{charge}, f.charges...)
		if f.charged != nil {
			f.charged(charge["id"].(string))
		}
		reply(http.StatusCreated, map[string]any{"data": subscription})
	case "GET /transactions/{id}":
		reply(http.StatusOK, map[string]any{"data": f.transactions[r.PathValue("id")]})
	case "GET /transactions/{id}/invoice":
		reply(http.StatusOK, map[string]any{"data": map[string]any{"url": "https://invoices.example/" + r.PathValue("id")}})
	case "GET /subscriptions/{id}":
		if r.URL.Query().Get("include") == "next_transaction" && subscription["scheduled_change"] == nil {
			subscription = maps.Clone(subscription)
			subscription["next_transaction"] = map[string]any{"details": map[string]any{"totals": map[string]any{"grand_total": "1995"}}}
		}
		reply(http.StatusOK, map[string]any{"data": subscription})
	case "POST /subscriptions/{id}/activate":
		subscription["status"], subscription["next_billed_at"] = "active", "2027-01-24T10:00:00Z"
		f.touch(subscription)
		reply(http.StatusOK, map[string]any{"data": subscription})
	case "PATCH /subscriptions/{id}":
		if f.declined {
			reply(http.StatusBadRequest, declinedPayment)
			return
		}
		if _, changed := body["scheduled_change"]; changed {
			subscription["scheduled_change"] = nil
		}
		if items, ok := body["items"].([]any); ok {
			if trialing := subscription["status"] == "trialing"; trialing != (body["proration_billing_mode"] == "do_not_bill") {
				reply(http.StatusBadRequest, map[string]any{"error": map[string]any{"type": "request_error", "code": "subscription_trialing_items_update_invalid_options", "detail": "invalid"}})
				return
			}
			entry := items[0].(map[string]any)
			subscription["items"] = []any{item(strings.ReplaceAll(strings.TrimPrefix(entry["price_id"].(string), "pri_"), "-", ":"))}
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

func price(key string) map[string]any {
	return map[string]any{
		"id": "pri_" + strings.ReplaceAll(key, ":", "-"), "status": "active",
		"custom_data": map[string]any{"postmovo_price": key},
	}
}

func subscription(id, status, updatedAt string, items ...any) map[string]any {
	return map[string]any{
		"id": id, "status": status, "customer_id": "ctm_1", "updated_at": updatedAt, "next_billed_at": "2027-01-23T10:00:00Z", "currency_code": "USD",
		"custom_data": map[string]any{"organization_id": "org-1"}, "scheduled_change": nil, "items": items,
	}
}

func item(key string) map[string]any {
	return map[string]any{"quantity": 1, "recurring": true, "price": price(key)}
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
		"GET /prices", "POST /transactions", "GET /transactions", "GET /transactions/{id}", "GET /transactions/{id}/invoice", "GET /subscriptions/{id}",
		"PATCH /subscriptions/{id}", "POST /subscriptions/{id}/cancel", "POST /subscriptions/{id}/activate",
		"POST /subscriptions/{id}/charge", "POST /subscriptions/{id}/charge/preview",
	} {
		mux.Handle(pattern, fake)
	}
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	plans := postmovoplans.NewService(db)
	plans.Sell(time.Time{})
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

	fake.subscriptions["sub_1"] = subscription("sub_1", "active", "2026-12-23T10:00:00Z", item("team:yearly"))
	require.ErrorIs(t, service.HandleWebhook(ctx, []byte(event), signed("something else")), ErrInvalidWebhook)
	require.Equal(t, postmovoplans.Free, standing().Plan, "an unsigned event changes nothing")

	deliver()
	require.Equal(t, postmovoplans.Team, standing().Plan)
	require.Equal(t, 15, standing().PaidChannels)
	require.Equal(t, "yearly", standing().BillingCycle)
	renewing, err := postmovoplans.RenewingSubscription(ctx, db, "org-1")
	require.NoError(t, err)
	require.True(t, renewing)

	// An older answer that arrives late changes nothing.
	fake.subscriptions["sub_1"] = subscription("sub_1", "active", "2026-12-23T09:00:00Z", item("essentials:monthly"))
	deliver()
	require.Equal(t, postmovoplans.Team, standing().Plan)

	// Paddle retries a failed payment; the plan stays meanwhile.
	fake.subscriptions["sub_1"] = subscription("sub_1", "past_due", "2026-12-23T11:00:00Z", item("team:yearly"))
	deliver()
	require.Equal(t, postmovoplans.Team, standing().Plan)
	require.True(t, standing().Subscription.PastDue())

	fake.subscriptions["sub_1"] = subscription("sub_1", "canceled", "2026-12-23T12:00:00Z", item("team:yearly"))
	deliver()
	require.Equal(t, postmovoplans.Free, standing().Plan)
}

func TestCheckoutSellsOneSubscription(t *testing.T) {
	t.Parallel()
	service, plans, fake, _ := newSellingInstance(t)
	ctx := t.Context()
	order := Order{Plan: postmovoplans.Essentials, Cycle: "monthly"}

	checkout, err := service.StartCheckout(ctx, "org-1", order)
	require.NoError(t, err)
	require.Equal(t, Checkout{TransactionID: "txn_new", Trial: true}, checkout)
	require.Equal(t, map[string]any{
		"items":       []any{map[string]any{"price_id": "pri_essentials-monthly-trial", "quantity": float64(1)}},
		"custom_data": map[string]any{"organization_id": "org-1"},
	}, fake.requests["POST /transactions"])

	fake.subscriptions["sub_1"] = subscription("sub_1", "trialing", "2026-12-23T10:00:00Z", item("essentials:monthly:trial"))
	fake.transactions["txn_new"] = map[string]any{"id": "txn_new", "subscription_id": "sub_1", "custom_data": map[string]any{"organization_id": "org-1"}}
	refusal := (*CustomerError)(nil)
	_, err = service.ConfirmCheckout(ctx, "org-2", "txn_new")
	require.ErrorAs(t, err, &refusal, "another organization's payment")
	links, err := service.ConfirmCheckout(ctx, "org-1", "txn_new")
	require.NoError(t, err)
	require.False(t, links, "it paid for a plan")
	standing, err := plans.Standing(ctx, "org-1")
	require.NoError(t, err)
	require.Equal(t, postmovoplans.Essentials, standing.Plan)
	require.True(t, standing.TrialActive)
	require.Equal(t, time.Date(2027, 1, 23, 10, 0, 0, 0, time.UTC), standing.TrialEndsAt.UTC())
	require.EqualValues(t, 5, standing.Limits.Channels)

	_, err = service.StartCheckout(ctx, "org-1", order)
	require.ErrorAs(t, err, &refusal, "one subscription per organization")

	// A second checkout that was already open is paid too: it ends at once.
	fake.subscriptions["sub_2"] = subscription("sub_2", "active", "2026-12-23T10:05:00Z", item("team:monthly"))
	require.NoError(t, service.Sync(ctx, "sub_2"))
	require.Equal(t, map[string]any{"effective_from": "immediately"}, fake.requests["POST /subscriptions/sub_2/cancel"])
	require.NoError(t, service.Sync(ctx, "sub_2"))
	standing, err = plans.Standing(ctx, "org-1")
	require.NoError(t, err)
	require.Equal(t, "sub_1", standing.Subscription.ID)
	require.Equal(t, postmovoplans.Essentials, standing.Plan)

	// It ended with the trial. Coming back later is paid from the first day.
	fake.subscriptions["sub_1"] = subscription("sub_1", "canceled", "2027-01-23T10:00:00Z", item("essentials:monthly:trial"))
	require.NoError(t, service.Sync(ctx, "sub_1"))
	checkout, err = service.StartCheckout(ctx, "org-1", Order{Plan: postmovoplans.Agency, Cycle: "yearly"})
	require.NoError(t, err)
	require.False(t, checkout.Trial)
	require.Equal(t, []any{map[string]any{"price_id": "pri_agency-yearly", "quantity": float64(1)}}, fake.requests["POST /transactions"]["items"])
}

func TestTheEndOfAFreeTrial(t *testing.T) {
	t.Parallel()
	service, plans, fake, _ := newSellingInstance(t)
	ctx := t.Context()
	charge := func() *Charge {
		t.Helper()
		next, err := service.FirstCharge(ctx, "org-1")
		require.NoError(t, err)
		return next
	}
	require.Nil(t, charge(), "no subscription")
	refusal := (*CustomerError)(nil)
	require.ErrorAs(t, service.Start(ctx, "org-1"), &refusal, "no subscription")

	fake.subscriptions["sub_1"] = subscription("sub_1", "trialing", "2026-12-23T10:00:00Z", item("essentials:monthly:trial"))
	require.NoError(t, service.Sync(ctx, "sub_1"))
	cost := Cost{Currency: "USD", Total: 1995}
	require.Equal(t, &Charge{Cost: cost, At: time.Date(2027, 1, 23, 10, 0, 0, 0, time.UTC)}, charge())
	due, err := service.PreviewStart(ctx, "org-1")
	require.NoError(t, err)
	require.Equal(t, cost, due)

	require.NoError(t, service.Cancel(ctx, "org-1"))
	require.Nil(t, charge(), "a canceled trial costs nothing")
	require.ErrorAs(t, service.Start(ctx, "org-1"), &refusal, "a canceled trial is kept first")
	require.NoError(t, service.Keep(ctx, "org-1"))

	require.NoError(t, service.Start(ctx, "org-1"))
	standing, err := plans.Standing(ctx, "org-1")
	require.NoError(t, err)
	require.False(t, standing.TrialActive)
	require.True(t, standing.Paid())
	require.Equal(t, time.Date(2027, 1, 24, 10, 0, 0, 0, time.UTC), standing.Subscription.RenewsAt.UTC())
	require.Nil(t, charge(), "a paid plan renews without a warning")
	_, err = service.PreviewStart(ctx, "org-1")
	require.ErrorAs(t, err, &refusal, "nothing is left to start")
	delete(fake.requests, "POST /subscriptions/sub_1/activate")
	require.NoError(t, service.Start(ctx, "org-1"))
	require.NotContains(t, fake.requests, "POST /subscriptions/sub_1/activate", "it is started once")
}

func TestChangeCancelAndKeep(t *testing.T) {
	t.Parallel()
	service, plans, fake, _ := newSellingInstance(t)
	ctx := t.Context()
	standing := func() postmovoplans.Standing {
		t.Helper()
		current, err := plans.Standing(ctx, "org-1")
		require.NoError(t, err)
		return current
	}
	order := Order{Plan: postmovoplans.Team, Cycle: "monthly"}

	// Nothing is due when the plan changes in the free trial.
	fake.subscriptions["sub_1"] = subscription("sub_1", "trialing", "2026-12-23T10:00:00Z", item("essentials:monthly:trial"))
	require.NoError(t, service.Sync(ctx, "sub_1"))
	require.NoError(t, service.ChangePlan(ctx, "org-1", order))
	require.Equal(t, "do_not_bill", fake.requests["PATCH /subscriptions/sub_1"]["proration_billing_mode"])
	require.Equal(t, postmovoplans.Team, standing().Plan)
	require.True(t, standing().TrialActive)

	fake.subscriptions["sub_1"] = subscription("sub_1", "active", "2026-12-24T10:01:30Z", item("essentials:monthly"))
	require.NoError(t, service.Sync(ctx, "sub_1"))
	refusal := (*CustomerError)(nil)
	fake.declined = true
	require.ErrorAs(t, service.ChangePlan(ctx, "org-1", order), &refusal)
	require.Equal(t, http.StatusPaymentRequired, refusal.Status)
	fake.declined = false
	require.Equal(t, postmovoplans.Essentials, standing().Plan, "a declined payment changes nothing")

	require.NoError(t, service.ChangePlan(ctx, "org-1", order))
	require.Equal(t, "prorated_immediately", fake.requests["PATCH /subscriptions/sub_1"]["proration_billing_mode"])
	require.Equal(t, postmovoplans.Team, standing().Plan)
	require.EqualValues(t, 15, standing().Limits.Channels)
	require.ErrorAs(t, service.ChangePlan(ctx, "org-1", order), &refusal, "the plan they have")

	require.NoError(t, service.Cancel(ctx, "org-1"))
	require.Equal(t, postmovoplans.Team, standing().Plan, "the paid period is used up first")
	require.Equal(t, time.Date(2027, 1, 23, 10, 0, 0, 0, time.UTC), standing().Subscription.EndsAt.UTC())
	require.ErrorAs(t, service.ChangePlan(ctx, "org-1", Order{Plan: postmovoplans.Agency, Cycle: "monthly"}), &refusal)

	require.NoError(t, service.Keep(ctx, "org-1"))
	require.True(t, standing().Subscription.EndsAt.IsZero())
}

func TestAPlanBoughtInThePhoneAppIsNotSoldAgain(t *testing.T) {
	t.Parallel()
	service, plans, fake, db := newSellingInstance(t)
	ctx := t.Context()
	bought := postmovoplans.Subscription{
		Store: postmovoplans.StoreAppStore, ID: "2000000123", Status: "active",
		UpdatedAt: time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC), RenewsAt: time.Date(2027, 1, 24, 10, 0, 0, 0, time.UTC),
	}
	require.NoError(t, plans.ApplySubscription(ctx, "org-1", bought, postmovoplans.Essentials, "monthly"))
	order := Order{Plan: postmovoplans.Team, Cycle: "monthly"}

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
	fake.subscriptions["sub_1"] = subscription("sub_1", "active", "2026-12-24T10:05:00Z", item("team:monthly"))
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
	require.NoError(t, plans.ApplySubscription(ctx, "org-1", bought, postmovoplans.Essentials, "monthly"))
	_, err = service.StartCheckout(ctx, "org-1", order)
	require.NoError(t, err)
	fake.subscriptions["sub_2"] = subscription("sub_2", "active", "2026-12-24T12:00:00Z", item("team:monthly"))
	require.NoError(t, service.Sync(ctx, "sub_2"))
	standing, err = plans.Standing(ctx, "org-1")
	require.NoError(t, err)
	require.Equal(t, postmovoplans.Team, standing.Plan)
	require.Equal(t, postmovoplans.StorePaddle, standing.Subscription.Store)
}

func TestInvoicesStayWhenASubscriptionEnds(t *testing.T) {
	t.Parallel()
	service, _, fake, _ := newSellingInstance(t)
	ctx := t.Context()
	bill := func(id, subscriptionID, organizationID, number string) {
		payment := transaction(id, "completed", "team:monthly")
		payment["subscription_id"], payment["custom_data"] = subscriptionID, map[string]any{"organization_id": organizationID}
		payment["billed_at"], payment["currency_code"] = "2026-12-24T10:00:00Z", "USD"
		payment["details"] = map[string]any{"totals": map[string]any{"total": "4095"}}
		if number != "" {
			payment["invoice_number"] = number
		}
		fake.transactions[id] = payment
		fake.charges = append([]any{payment}, fake.charges...)
	}
	fake.subscriptions["sub_1"] = subscription("sub_1", "active", "2026-12-23T10:00:00Z", item("team:monthly"))
	require.NoError(t, service.Sync(ctx, "sub_1"))
	bill("txn_1", "sub_1", "org-1", "10-1")
	fake.subscriptions["sub_1"] = subscription("sub_1", "canceled", "2026-12-23T11:00:00Z", item("team:monthly"))
	require.NoError(t, service.Sync(ctx, "sub_1"))
	fake.subscriptions["sub_2"] = subscription("sub_2", "active", "2026-12-23T12:00:00Z", item("team:monthly"))
	require.NoError(t, service.Sync(ctx, "sub_2"))
	bill("txn_2", "sub_2", "org-1", "10-2")
	bill("txn_3", "sub_3", "org-2", "10-3")
	bill("txn_4", "sub_2", "org-1", "")

	invoices, err := service.Invoices(ctx, "org-1")
	require.NoError(t, err)
	numbers := make([]string, 0, len(invoices))
	for _, invoice := range invoices {
		numbers = append(numbers, invoice.Number)
	}
	require.Equal(t, []string{"10-2", "10-1"}, numbers, "not the one the same person pays for another organization")
	require.EqualValues(t, 4095, invoices[0].Total)

	url, err := service.InvoiceURL(ctx, "org-1", "txn_1")
	require.NoError(t, err)
	require.Equal(t, "https://invoices.example/txn_1", url)
	refusal := (*CustomerError)(nil)
	_, err = service.InvoiceURL(ctx, "org-1", "txn_3")
	require.ErrorAs(t, err, &refusal)
}

func TestAPackOfXPostsWithALinkIsPaidAndAddedOnce(t *testing.T) {
	t.Parallel()
	service, plans, fake, _ := newSellingInstance(t)
	ctx := t.Context()
	bought := func() int64 {
		t.Helper()
		standing, err := plans.Standing(ctx, "org-1")
		require.NoError(t, err)
		posts, err := plans.XPosts(ctx, standing)
		require.NoError(t, err)
		return posts.LinksBought
	}
	completed := func(id string) {
		t.Helper()
		event := `{"event_type":"transaction.completed","data":{"id":"` + id + `"}}`
		require.NoError(t, service.HandleWebhook(ctx, []byte(event), signed(event)))
	}
	buy := func() error {
		_, err := service.BuyXLinks(ctx, "org-1")
		return err
	}
	refusal := (*CustomerError)(nil)
	require.ErrorAs(t, buy(), &refusal, "there is no card to charge")

	fake.subscriptions["sub_1"] = subscription("sub_1", "trialing", "2026-12-23T10:00:00Z", item("essentials:monthly:trial"))
	require.NoError(t, service.Sync(ctx, "sub_1"))
	cost, err := service.PreviewXLinks(ctx, "org-1")
	require.NoError(t, err)
	require.Equal(t, Cost{Currency: "USD", Total: 1050}, cost)

	fake.declined = true
	require.ErrorAs(t, buy(), &refusal)
	require.Equal(t, http.StatusPaymentRequired, refusal.Status)
	require.Zero(t, bought())
	fake.declined = false

	fake.silent = true
	require.ErrorAs(t, buy(), &refusal)
	require.Equal(t, http.StatusBadGateway, refusal.Status)
	require.Contains(t, refusal.Message, "Check your invoices")
	fake.silent = false

	added, err := service.BuyXLinks(ctx, "org-1")
	require.NoError(t, err)
	require.True(t, added)
	require.EqualValues(t, 40, bought())
	completed("txn_charge1")
	require.EqualValues(t, 40, bought(), "the webhook of the same payment adds nothing")

	// The webhook is faster than the answer to the charge.
	fake.charged = func(id string) {
		_, err := plans.AddXLinks(ctx, "org-1", id, 40)
		require.NoError(t, err)
	}
	added, err = service.BuyXLinks(ctx, "org-1")
	require.NoError(t, err)
	require.True(t, added, "the pack is there, whoever added it")
	require.EqualValues(t, 80, bought())

	// The webhook alone adds a pack whose charge nobody waited for. A renewal
	// has none, and an unpaid charge is not worth one.
	fake.transactions["txn_late"] = transaction("txn_late", "completed", "x_links")
	completed("txn_late")
	require.EqualValues(t, 120, bought())
	fake.transactions["txn_renewal"] = transaction("txn_renewal", "completed", "essentials:monthly")
	completed("txn_renewal")
	fake.transactions["txn_unpaid"] = transaction("txn_unpaid", "past_due", "x_links")
	completed("txn_unpaid")
	require.EqualValues(t, 120, bought())

	require.NoError(t, service.Cancel(ctx, "org-1"))
	require.ErrorAs(t, buy(), &refusal, "a plan that ends gets no more")
	require.Len(t, fake.charges, 2)
}

// A plan bought in the phone app has no card at Paddle: its pack is paid in the
// browser, by itself.
func TestAPlanOfThePhoneAppPaysForAPackOnTheWeb(t *testing.T) {
	t.Parallel()
	service, plans, fake, _ := newSellingInstance(t)
	ctx := t.Context()
	refusal := (*CustomerError)(nil)
	_, err := service.CheckoutXLinks(ctx, "org-1")
	require.ErrorAs(t, err, &refusal, "no plan")

	store := postmovoplans.Subscription{
		Store: postmovoplans.StoreGooglePlay, ID: "GPA.1", Status: "active",
		UpdatedAt: time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC), RenewsAt: time.Date(2027, 1, 24, 10, 0, 0, 0, time.UTC),
	}
	require.NoError(t, plans.ApplySubscription(ctx, "org-1", store, postmovoplans.Essentials, "monthly"))
	_, err = service.BuyXLinks(ctx, "org-1")
	require.ErrorAs(t, err, &refusal, "there is no card to charge")
	checkout, err := service.CheckoutXLinks(ctx, "org-1")
	require.NoError(t, err)
	require.Equal(t, Checkout{TransactionID: "txn_new"}, checkout)
	require.Equal(t, map[string]any{
		"items":       []any{map[string]any{"price_id": "pri_x_links", "quantity": float64(1)}},
		"custom_data": map[string]any{"organization_id": "org-1"},
	}, fake.requests["POST /transactions"])

	links := func() int64 {
		t.Helper()
		standing, err := plans.Standing(ctx, "org-1")
		require.NoError(t, err)
		require.Equal(t, postmovoplans.Essentials, standing.Plan, "the plan stays as it is")
		posts, err := plans.XPosts(ctx, standing)
		require.NoError(t, err)
		return posts.LinksBought
	}
	payment := transaction("txn_new", "ready", "x_links")
	payment["subscription_id"] = nil
	fake.transactions["txn_new"] = payment
	confirm := func() bool {
		t.Helper()
		added, err := service.ConfirmCheckout(ctx, "org-1", "txn_new")
		require.NoError(t, err)
		return added
	}
	require.False(t, confirm(), "nothing is paid yet")
	require.Zero(t, links())
	_, err = plans.AddXLinks(ctx, "org-1", "txn_other", 40)
	require.NoError(t, err)
	require.False(t, confirm(), "another pack says nothing about this payment")
	payment["status"] = "paid"
	_, err = service.ConfirmCheckout(ctx, "org-2", "txn_new")
	require.ErrorAs(t, err, &refusal, "another organization's payment")
	require.True(t, confirm())
	require.EqualValues(t, 80, links())
	require.True(t, confirm(), "it is still there when asked again")
	event := `{"event_type":"transaction.completed","data":{"id":"txn_new"}}`
	require.NoError(t, service.HandleWebhook(ctx, []byte(event), signed(event)))
	require.EqualValues(t, 80, links(), "the webhook of the same payment adds nothing")

	store.EndsAt, store.UpdatedAt = store.RenewsAt, store.UpdatedAt.Add(time.Hour)
	require.NoError(t, plans.ApplySubscription(ctx, "org-1", store, postmovoplans.Essentials, "monthly"))
	_, err = service.CheckoutXLinks(ctx, "org-1")
	require.ErrorAs(t, err, &refusal, "a plan that ends gets no more")
}

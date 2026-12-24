package postmovostores

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/testdb"
)

const (
	orgOne   = "11111111-1111-4111-8111-111111111111"
	orgTwo   = "22222222-2222-4222-8222-222222222222"
	orgTest  = "33333333-3333-4333-8333-333333333333"
	pushedAs = "push@example.iam.gserviceaccount.com"
	audience = "https://app.example.com" + PushPath
)

var start = time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)

// chain signs like the App Store: a root, a marked intermediate, a marked leaf.
type chain struct {
	root *x509.Certificate
	leaf *ecdsa.PrivateKey
	x5c  []string
}

func newChain(t *testing.T, leafMark, intermediateMark asn1.ObjectIdentifier) chain {
	t.Helper()
	issue := func(name string, serial int64, ca bool, mark asn1.ObjectIdentifier, parent *x509.Certificate, signer *ecdsa.PrivateKey) (*x509.Certificate, *ecdsa.PrivateKey) {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		require.NoError(t, err)
		template := &x509.Certificate{
			SerialNumber: big.NewInt(serial), Subject: pkix.Name{CommonName: name}, NotBefore: start.AddDate(-1, 0, 0), NotAfter: start.AddDate(2, 0, 0),
			IsCA: ca, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageDigitalSignature,
		}
		if ca {
			template.KeyUsage = x509.KeyUsageCertSign
		}
		if mark != nil {
			template.ExtraExtensions = []pkix.Extension{{Id: mark, Value: []byte{5, 0}}}
		}
		if parent == nil {
			parent, signer = template, key
		}
		raw, err := x509.CreateCertificate(rand.Reader, template, parent, &key.PublicKey, signer)
		require.NoError(t, err)
		certificate, err := x509.ParseCertificate(raw)
		require.NoError(t, err)
		return certificate, key
	}
	root, rootKey := issue("Root", 1, true, nil, nil, nil)
	intermediate, intermediateKey := issue("Intermediate", 2, true, intermediateMark, root, rootKey)
	leaf, leafKey := issue("Leaf", 3, false, leafMark, intermediate, intermediateKey)
	out := chain{root: root, leaf: leafKey}
	for _, certificate := range []*x509.Certificate{leaf, intermediate, root} {
		out.x5c = append(out.x5c, base64.StdEncoding.EncodeToString(certificate.Raw))
	}
	return out
}

func (c chain) sign(t *testing.T, payload map[string]any) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims(payload))
	token.Header["x5c"] = c.x5c
	signed, err := token.SignedString(c.leaf)
	require.NoError(t, err)
	return signed
}

type appleSubscription struct {
	status               int
	transaction, renewal map[string]any
}

// fakeStores answers with the shapes in Apple's and Google's documentation.
type fakeStores struct {
	sync.Mutex
	t            *testing.T
	chain        chain
	apple        map[string]appleSubscription
	play         map[string]map[string]any
	gone         map[string]bool
	down         bool
	acknowledged []string
	refunded     []string
}

func (f *fakeStores) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.Lock()
	defer f.Unlock()
	reply := func(payload any) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(payload); err != nil {
			f.t.Error(err)
		}
	}
	body, _ := io.ReadAll(r.Body)
	token, action, _ := strings.Cut(r.PathValue("token"), ":")
	if f.down && r.URL.Path != "/token" {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	switch r.Pattern {
	case "GET /inApps/v1/subscriptions/{token}":
		claims := jwt.MapClaims{}
		sent, _, err := jwt.NewParser().ParseUnverified(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), claims)
		if err != nil || sent.Header["kid"] != "KEY1" || claims["bid"] != AppID || claims["iss"] != "issuer" || claims["aud"] != "appstoreconnect-v1" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		found, ok := f.apple[token]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		reply(map[string]any{"bundleId": AppID, "data": []any{map[string]any{"subscriptionGroupIdentifier": "1", "lastTransactions": []any{map[string]any{
			"originalTransactionId": token, "status": found.status,
			"signedTransactionInfo": f.chain.sign(f.t, found.transaction), "signedRenewalInfo": f.chain.sign(f.t, found.renewal),
		}}}}})
	case "POST /token":
		reply(map[string]any{"access_token": "play-access", "token_type": "Bearer", "expires_in": 3600})
	case "GET /androidpublisher/v3/applications/com.postmovo.app/purchases/subscriptionsv2/tokens/{token}":
		switch purchase, ok := f.play[token]; {
		case r.Header.Get("Authorization") != "Bearer play-access":
			w.WriteHeader(http.StatusUnauthorized)
		case f.gone[token]:
			w.WriteHeader(http.StatusGone)
		case !ok:
			w.WriteHeader(http.StatusNotFound)
		default:
			reply(purchase)
		}
	case "POST /androidpublisher/v3/applications/com.postmovo.app/purchases/subscriptions/postmovo/tokens/{token}":
		if action != "acknowledge" {
			f.t.Errorf("unexpected action %s", action)
		}
		f.acknowledged = append(f.acknowledged, token)
		f.play[token]["acknowledgementState"] = "ACKNOWLEDGEMENT_STATE_ACKNOWLEDGED"
		reply(map[string]any{})
	case "POST /androidpublisher/v3/applications/com.postmovo.app/purchases/subscriptionsv2/tokens/{token}":
		if action != "revoke" || !strings.Contains(string(body), "fullRefund") {
			f.t.Errorf("unexpected action %s", action)
		}
		f.refunded = append(f.refunded, token)
		reply(map[string]any{})
	default:
		f.t.Errorf("unexpected store call %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusNotFound)
	}
}

type shop struct {
	t       *testing.T
	db      *bun.DB
	service *Service
	plans   *postmovoplans.Service
	fake    *fakeStores
	now     time.Time
	google  *rsa.PrivateKey
}

func newShop(t *testing.T) *shop {
	t.Helper()
	s := &shop{t: t, db: testdb.New(t), now: start}
	_, err := s.db.NewInsert().Model(&models.User{ID: "owner", Email: "owner@example.com", PasswordHash: "hash"}).Exec(t.Context())
	require.NoError(t, err)
	for _, id := range []string{orgOne, orgTwo, orgTest} {
		_, err := s.db.NewInsert().Model(&models.Organization{ID: id, Name: id[:4], CreatedByID: "owner"}).Exec(t.Context())
		require.NoError(t, err)
	}
	s.fake = &fakeStores{t: t, chain: newChain(t, appStoreLeafMark, appStoreIntermediateMark), apple: map[string]appleSubscription{}, play: map[string]map[string]any{}, gone: map[string]bool{}}
	s.google, err = rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	mux := http.NewServeMux()
	for _, pattern := range []string{
		"GET /inApps/v1/subscriptions/{token}", "POST /token",
		"GET /androidpublisher/v3/applications/com.postmovo.app/purchases/subscriptionsv2/tokens/{token}",
		"POST /androidpublisher/v3/applications/com.postmovo.app/purchases/subscriptions/postmovo/tokens/{token}",
		"POST /androidpublisher/v3/applications/com.postmovo.app/purchases/subscriptionsv2/tokens/{token}",
	} {
		mux.Handle(pattern, s.fake)
	}
	mux.HandleFunc("GET /certs", func(w http.ResponseWriter, _ *http.Request) {
		encode := base64.RawURLEncoding.EncodeToString
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []any{map[string]any{
			"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "g1", "n": encode(s.google.N.Bytes()), "e": encode(big.NewInt(int64(s.google.E)).Bytes()),
		}}})
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	appKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	account, err := json.Marshal(map[string]string{
		"client_email": "reader@example.iam.gserviceaccount.com", "private_key": privatePEM(t, s.google), "private_key_id": "g1", "token_uri": server.URL + "/token",
	})
	require.NoError(t, err)
	roots := x509.NewCertPool()
	roots.AddCert(s.fake.chain.root)
	s.plans = postmovoplans.NewService(s.db)
	s.service, err = NewService(s.db, s.plans, Config{
		AppStoreIssuerID: "issuer", AppStoreKeyID: "KEY1", AppStorePrivateKey: strings.ReplaceAll(privatePEM(t, appKey), "\n", `\n`),
		PlayServiceAccount: string(account), PlayPushAccount: pushedAs, PlayPushAudience: audience, TestOrganizations: []string{orgTest},
		AppStoreRoots: roots, AppStoreURL: server.URL, PlayURL: server.URL, GoogleKeysURL: server.URL + "/certs",
	})
	require.NoError(t, err)
	s.service.now = func() time.Time { return s.now }
	return s
}

func privatePEM(t *testing.T, key any) string {
	t.Helper()
	raw, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: raw}))
}

// apple puts a subscription at Apple and returns the transaction the phone gets.
func (s *shop) apple(id, organization, product string, status int, until time.Time, change func(*appleSubscription)) string {
	subscription := appleSubscription{
		status: status,
		transaction: map[string]any{
			"originalTransactionId": id, "transactionId": id + "1", "bundleId": AppID, "productId": product, "environment": "Production",
			"inAppOwnershipType": "PURCHASED", "expiresDate": until.UnixMilli(), "signedDate": s.now.UnixMilli(), "appAccountToken": organization,
		},
		renewal: map[string]any{"originalTransactionId": id, "autoRenewProductId": product, "autoRenewStatus": 1, "signedDate": s.now.UnixMilli()},
	}
	if change != nil {
		change(&subscription)
	}
	s.fake.apple[id] = subscription
	return s.fake.chain.sign(s.t, subscription.transaction)
}

func (s *shop) appleNotifies(transaction string) error {
	payload := s.fake.chain.sign(s.t, map[string]any{
		"notificationType": "DID_RENEW", "version": "2.0", "signedDate": s.now.UnixMilli(), "data": map[string]any{"bundleId": AppID, "signedTransactionInfo": transaction},
	})
	body, err := json.Marshal(map[string]string{"signedPayload": payload})
	require.NoError(s.t, err)
	return s.service.AppStoreNotification(s.t.Context(), body)
}

// play puts a purchase at Google.
func (s *shop) play(token, organization, product, status string, until time.Time, change func(map[string]any)) {
	purchase := map[string]any{
		"subscriptionState": "SUBSCRIPTION_STATE_" + status, "acknowledgementState": "ACKNOWLEDGEMENT_STATE_PENDING",
		"externalAccountIdentifiers": map[string]any{"obfuscatedExternalAccountId": organization},
		"lineItems": []any{map[string]any{
			"productId": PlaySubscription, "expiryTime": until.Format(time.RFC3339Nano), "autoRenewingPlan": map[string]any{"autoRenewEnabled": true},
			"offerDetails": map[string]any{"basePlanId": product},
		}},
	}
	if change != nil {
		change(purchase)
	}
	s.fake.play[token] = purchase
}

func (s *shop) googleNotifies(token string, change func(jwt.MapClaims)) error {
	claims := jwt.MapClaims{"iss": "https://accounts.google.com", "aud": audience, "email": pushedAs, "email_verified": true, "iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix()}
	if change != nil {
		change(claims)
	}
	bearer := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	bearer.Header["kid"] = "g1"
	signed, err := bearer.SignedString(s.google)
	require.NoError(s.t, err)
	data := fmt.Sprintf(`{"version":"1.0","packageName":%q,"subscriptionNotification":{"notificationType":4,"purchaseToken":%q}}`, AppID, token)
	body, err := json.Marshal(map[string]any{"message": map[string]any{"data": []byte(data), "messageId": "1"}})
	require.NoError(s.t, err)
	return s.service.GooglePlayNotification(s.t.Context(), "Bearer "+signed, body)
}

func (s *shop) claim(organization string, store postmovoplans.Store, proof string) error {
	return s.service.Claim(s.t.Context(), organization, store, proof)
}

// has checks the plan as product@status, or "free".
func (s *shop) has(organization, want, why string) postmovoplans.Standing {
	s.t.Helper()
	standing, err := s.plans.Standing(s.t.Context(), organization)
	require.NoError(s.t, err)
	got := "free"
	if standing.Plan != postmovoplans.Free {
		got = Product{Plan: standing.Plan, Cycle: standing.BillingCycle}.ID() + "@" + standing.Subscription.Status
	}
	require.Equal(s.t, want, got, why)
	return standing
}

func TestProductIDs(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, plan := range []postmovoplans.Plan{postmovoplans.Essentials, postmovoplans.Team, postmovoplans.Agency} {
		for _, cycle := range []string{"monthly", "yearly"} {
			product := Product{Plan: plan, Cycle: cycle}
			read, ok := ParseProduct(product.ID())
			require.True(t, ok)
			require.Equal(t, product, read)
			seen[product.ID()] = true
		}
	}
	require.Len(t, seen, 6)
	require.True(t, seen["teamyearly"], "the app has the same names")
	for _, id := range []string{"", "team", "team3yearly", "teamweekly", "freemonthly", "teamyearlyx", "team-yearly"} {
		_, ok := ParseProduct(id)
		require.False(t, ok, id)
	}
}

func TestOnlyTextsSignedByTheAppStoreCount(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	good := s.apple("100", orgOne, "teammonthly", appleActive, start.AddDate(0, 1, 0), nil)

	payload := s.fake.apple["100"].transaction
	parts := strings.Split(good, ".")
	changed, err := json.Marshal(map[string]any{"originalTransactionId": "999", "bundleId": AppID, "environment": "Production", "signedDate": start.UnixMilli()})
	require.NoError(t, err)
	expired := map[string]any{}
	other := map[string]any{}
	for key, value := range payload {
		expired[key], other[key] = value, value
	}
	expired["signedDate"] = start.AddDate(5, 0, 0).UnixMilli()
	other["bundleId"] = "com.example.other"
	for name, proof := range map[string]string{
		"another root":              newChain(t, appStoreLeafMark, appStoreIntermediateMark).sign(t, payload),
		"a leaf for something else": newChain(t, nil, appStoreIntermediateMark).sign(t, payload),
		"a changed payload":         parts[0] + "." + base64.RawURLEncoding.EncodeToString(changed) + "." + parts[2],
		"a chain that has ended":    s.fake.chain.sign(t, expired),
		"another app":               s.fake.chain.sign(t, other),
		"no text at all":            "abc",
	} {
		require.ErrorIs(t, s.claim(orgOne, postmovoplans.StoreAppStore, proof), ErrNotAPurchase, name)
	}
	// The same root, but a certificate Apple did not make for the App Store.
	unmarked := newChain(t, nil, nil)
	s.service.apple.roots.AddCert(unmarked.root)
	require.ErrorIs(t, s.claim(orgOne, postmovoplans.StoreAppStore, unmarked.sign(t, payload)), ErrNotAPurchase)
	s.has(orgOne, "free", "nothing was bought")

	require.ErrorIs(t, s.service.AppStoreNotification(t.Context(), []byte(`{"signedPayload":"a.b.c"}`)), ErrInvalidNotification)
	require.NoError(t, s.claim(orgOne, postmovoplans.StoreAppStore, good))
	s.has(orgOne, "teammonthly@active", "the real one counts")
}

func TestAppStoreSubscriptionThroughItsLife(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	month := start.AddDate(0, 1, 0)
	proof := s.apple("100", orgOne, "essentialsmonthly", appleActive, month, nil)
	require.NoError(t, s.claim(orgOne, postmovoplans.StoreAppStore, proof))
	require.WithinDuration(t, month, s.has(orgOne, "essentialsmonthly@active", "bought").Subscription.RenewsAt, 0)

	step := func(want, why string, product string, status int, until time.Time, change func(*appleSubscription)) postmovoplans.Standing {
		t.Helper()
		s.now = s.now.Add(time.Hour)
		require.NoError(t, s.appleNotifies(s.apple("100", orgOne, product, status, until, change)))
		return s.has(orgOne, want, why)
	}
	step("teammonthly@active", "an upgrade counts at once", "teammonthly", appleActive, month, nil)

	standing := step("teammonthly@active", "a smaller plan waits for the end", "teammonthly", appleActive, month, func(a *appleSubscription) { a.renewal["autoRenewProductId"] = "essentialsyearly" })
	offer, err := s.service.Offer(t.Context(), standing)
	require.NoError(t, err)
	require.Equal(t, "essentialsyearly", offer.Next.ID())
	require.WithinDuration(t, month, offer.Next.At, 0)

	s.now = month
	year := month.AddDate(1, 0, 0)
	standing = step("essentialsyearly@active", "the smaller plan has begun", "essentialsyearly", appleActive, year, nil)
	offer, err = s.service.Offer(t.Context(), standing)
	require.NoError(t, err)
	require.Nil(t, offer.Next)

	standing = step("essentialsyearly@active", "canceled but paid for", "essentialsyearly", appleActive, year, func(a *appleSubscription) { a.renewal["autoRenewStatus"] = 0 })
	require.WithinDuration(t, year, standing.Subscription.EndsAt, 0)
	require.True(t, standing.Subscription.RenewsAt.IsZero())

	step("essentialsyearly@past_due", "the plan stays in the grace period", "essentialsyearly", appleGrace, year, func(a *appleSubscription) {
		a.renewal["gracePeriodExpiresDate"] = year.AddDate(0, 0, 16).UnixMilli()
	})
	step("free", "Apple gives no access while it only retries", "essentialsyearly", appleRetry, year, nil)
	step("essentialsyearly@active", "the payment came through", "essentialsyearly", appleActive, year.AddDate(1, 0, 0), nil)
	step("free", "refunded", "essentialsyearly", appleRevoked, year, func(a *appleSubscription) { a.transaction["revocationDate"] = s.now.UnixMilli() })
	step("free", "expired", "essentialsyearly", 2, year, nil)
	require.ErrorIs(t, s.claim(orgOne, postmovoplans.StoreAppStore, proof), ErrEnded)
}

func TestAPurchasePaysForOneOrganization(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	month := start.AddDate(0, 1, 0)
	proof := s.apple("100", orgOne, "teammonthly", appleActive, month, nil)
	require.ErrorIs(t, s.claim(orgTwo, postmovoplans.StoreAppStore, proof), ErrElsewhere, "it names the organization it was bought for")
	s.has(orgTwo, "free", "refused")
	s.has(orgOne, "teammonthly@active", "the right one still gets it")

	// The same Apple ID buys for another organization: one subscription, so it moves.
	s.now = s.now.Add(time.Hour)
	proof = s.apple("100", orgTwo, "agencymonthly", appleActive, month, nil)
	require.NoError(t, s.claim(orgTwo, postmovoplans.StoreAppStore, proof))
	s.has(orgOne, "free", "moved away")
	s.has(orgTwo, "agencymonthly@active", "moved here")

	// Shared by the family: somebody else paid.
	shared := s.apple("200", orgOne, "teammonthly", appleActive, month, func(a *appleSubscription) { a.transaction["inAppOwnershipType"] = "FAMILY_SHARED" })
	require.ErrorIs(t, s.claim(orgOne, postmovoplans.StoreAppStore, shared), ErrNotAPurchase)

	// Its organization is gone: the buyer may use it for the next one.
	s.play("lost", "44444444-4444-4444-8444-444444444444", "essentialsmonthly", "ACTIVE", month, nil)
	require.NoError(t, s.googleNotifies("lost", nil), "a notification alone gives it to nobody")
	require.NoError(t, s.claim(orgOne, postmovoplans.StoreGooglePlay, "lost"))
	s.has(orgOne, "essentialsmonthly@active", "restored")
	require.ErrorIs(t, s.claim(orgTwo, postmovoplans.StoreGooglePlay, "lost"), ErrElsewhere)
}

func TestAnOrganizationNeverPaysTwice(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	month := start.AddDate(0, 1, 0)
	web := postmovoplans.Subscription{Store: postmovoplans.StorePaddle, ID: "sub_1", Status: "active", UpdatedAt: start, RenewsAt: month}
	require.NoError(t, s.plans.ApplySubscription(t.Context(), orgOne, web, postmovoplans.Team, "monthly"))

	require.ErrorIs(t, s.claim(orgOne, postmovoplans.StoreAppStore, s.apple("100", orgOne, "teammonthly", appleActive, month, nil)), ErrPaidElsewhere)
	s.play("second", orgOne, "teammonthly", "ACTIVE", month, nil)
	require.ErrorIs(t, s.claim(orgOne, postmovoplans.StoreGooglePlay, "second"), ErrPaidElsewhere)
	require.Equal(t, []string{"second"}, s.fake.refunded, "Google gives the money back")
	require.Empty(t, s.fake.acknowledged)
	s.has(orgOne, "teammonthly@active", "the web's plan stays")

	// A phone subscription that ended without a notification is in nobody's way.
	require.NoError(t, s.claim(orgTwo, postmovoplans.StoreAppStore, s.apple("200", orgTwo, "teammonthly", appleActive, month, nil)))
	s.now = month.Add(time.Minute)
	s.apple("200", orgTwo, "teammonthly", 2, month, nil)
	s.play("new", orgTwo, "essentialsmonthly", "ACTIVE", month.AddDate(0, 1, 0), nil)
	require.NoError(t, s.claim(orgTwo, postmovoplans.StoreGooglePlay, "new"))
	s.has(orgTwo, "essentialsmonthly@active", "bought anew")
	require.Equal(t, []string{"new"}, s.fake.acknowledged)
}

func TestTestPurchasesNeedANamedOrganization(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	month := start.AddDate(0, 1, 0)
	sandbox := func(a *appleSubscription) { a.transaction["environment"] = "Sandbox" }
	testCard := func(p map[string]any) { p["testPurchase"] = map[string]any{} }
	require.ErrorIs(t, s.claim(orgOne, postmovoplans.StoreAppStore, s.apple("100", orgOne, "teammonthly", appleActive, month, sandbox)), ErrTest)
	s.play("free-lunch", orgOne, "teammonthly", "ACTIVE", month, testCard)
	require.ErrorIs(t, s.claim(orgOne, postmovoplans.StoreGooglePlay, "free-lunch"), ErrTest)
	require.NoError(t, s.googleNotifies("free-lunch", nil))
	s.has(orgOne, "free", "tests give nothing")

	require.NoError(t, s.claim(orgTest, postmovoplans.StoreAppStore, s.apple("200", orgTest, "teammonthly", appleActive, month, sandbox)))
	s.has(orgTest, "teammonthly@active", "the reviewers' organization")
}

func TestGooglePlaySubscriptionThroughItsLife(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	month := start.AddDate(0, 1, 0)
	s.play("a", orgOne, "essentialsmonthly", "PENDING", time.Time{}, nil)
	require.ErrorIs(t, s.claim(orgOne, postmovoplans.StoreGooglePlay, "a"), ErrPending)
	s.has(orgOne, "free", "nothing is paid yet")
	require.ErrorIs(t, s.claim(orgOne, postmovoplans.StoreGooglePlay, "made-up"), ErrNotAPurchase)

	for name, change := range map[string]func(jwt.MapClaims){
		"another audience": func(c jwt.MapClaims) { c["aud"] = "https://example.org" },
		"another sender":   func(c jwt.MapClaims) { c["email"] = "stranger@example.com" },
		"an old token":     func(c jwt.MapClaims) { c["exp"] = time.Now().Add(-time.Hour).Unix() },
	} {
		require.ErrorIs(t, s.googleNotifies("a", change), ErrInvalidNotification, name)
	}

	step := func(want, why, status string, until time.Time, change func(map[string]any)) postmovoplans.Standing {
		t.Helper()
		s.now = s.now.Add(time.Hour)
		s.play("a", orgOne, "essentialsmonthly", status, until, change)
		require.NoError(t, s.googleNotifies("a", nil))
		return s.has(orgOne, want, why)
	}
	step("essentialsmonthly@active", "paid", "ACTIVE", month, nil)
	require.Equal(t, []string{"a"}, s.fake.acknowledged, "or Google refunds it")
	require.WithinDuration(t, month, step("essentialsmonthly@active", "canceled but paid for", "CANCELED", month, nil).Subscription.EndsAt, 0)
	step("essentialsmonthly@past_due", "grace period", "IN_GRACE_PERIOD", month, nil)
	step("free", "account hold", "ON_HOLD", start, nil)
	step("essentialsmonthly@active", "recovered", "ACTIVE", month, nil)
	step("free", "paused", "PAUSED", start, func(p map[string]any) {
		p["pausedStateContext"] = map[string]any{"autoResumeTime": month.Format(time.RFC3339)}
	})
	step("essentialsmonthly@active", "resumed", "ACTIVE", month, nil)
	step("free", "canceled after a hold", "CANCELED", start, nil)
	step("free", "expired or refunded", "EXPIRED", start, nil)
}

func replacing(token string) func(map[string]any) {
	return func(p map[string]any) { p["linkedPurchaseToken"] = token }
}

func replaced(p map[string]any) {
	p["canceledStateContext"] = map[string]any{"replacementCancellation": map[string]any{}}
}

func TestGooglePlayChangesOfPlan(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	month := start.AddDate(0, 1, 0)
	s.play("a", orgOne, "essentialsmonthly", "ACTIVE", month, nil)
	require.NoError(t, s.claim(orgOne, postmovoplans.StoreGooglePlay, "a"))

	// Google ends the old purchase first; the plan must not fall to Free between.
	s.now = s.now.Add(time.Hour)
	s.play("a", orgOne, "essentialsmonthly", "EXPIRED", s.now, replaced)
	require.NoError(t, s.googleNotifies("a", nil))
	s.has(orgOne, "essentialsmonthly@active", "waiting for the new purchase")
	s.play("b", orgOne, "agencymonthly", "ACTIVE", month, replacing("a"))
	require.NoError(t, s.googleNotifies("b", nil))
	s.has(orgOne, "agencymonthly@active", "an upgrade counts at once")

	// A smaller plan: Google starts it now, the larger one is paid for until the end.
	// The purchase in between never reached the server.
	s.now = s.now.Add(time.Hour)
	s.play("b", orgOne, "agencymonthly", "EXPIRED", s.now, replaced)
	s.play("between", orgOne, "teammonthly", "EXPIRED", s.now, replacing("b"))
	s.play("c", orgOne, "essentialsmonthly", "ACTIVE", month, replacing("between"))
	require.NoError(t, s.claim(orgOne, postmovoplans.StoreGooglePlay, "c"))
	require.NoError(t, s.googleNotifies("b", nil), "late news about the old one")
	require.NoError(t, s.googleNotifies("c", nil))
	standing := s.has(orgOne, "agencymonthly@active", "paid for until the end")
	offer, err := s.service.Offer(t.Context(), standing)
	require.NoError(t, err)
	require.Equal(t, "essentialsmonthly", offer.Next.ID())
	require.Empty(t, s.fake.refunded)

	// No notification comes at the renewal; the check finds it.
	s.now = month.Add(checkAfterEnd + time.Minute)
	s.play("c", orgOne, "essentialsmonthly", "ACTIVE", month.AddDate(0, 1, 0), replacing("between"))
	require.NoError(t, s.service.Check(t.Context()))
	s.has(orgOne, "essentialsmonthly@active", "the smaller plan has begun")
}

func TestAFreeTrialOfAStoreIsATrialHere(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	month, ends := start.AddDate(0, 1, 0), start.AddDate(0, 0, 14)
	proof := s.apple("100", orgOne, "teammonthly", appleActive, ends, func(a *appleSubscription) { a.transaction["offerDiscountType"] = "FREE_TRIAL" })
	require.NoError(t, s.claim(orgOne, postmovoplans.StoreAppStore, proof))
	standing := s.has(orgOne, "teammonthly@trialing", "nothing was paid yet")
	require.True(t, standing.TrialActive)
	require.WithinDuration(t, ends, standing.TrialEndsAt, 0)
	s.now = ends
	require.NoError(t, s.appleNotifies(s.apple("100", orgOne, "teammonthly", appleActive, month, nil)))
	require.False(t, s.has(orgOne, "teammonthly@active", "the first payment").TrialActive)

	phase := func(name string, value any, more func(map[string]any)) func(map[string]any) {
		return func(p map[string]any) {
			p["lineItems"].([]any)[0].(map[string]any)["offerPhase"] = map[string]any{name: value}
			if more != nil {
				more(p)
			}
		}
	}
	s.now = start
	s.play("a", orgTwo, "essentialsmonthly", "ACTIVE", ends, phase("freeTrial", map[string]any{}, nil))
	require.NoError(t, s.claim(orgTwo, postmovoplans.StoreGooglePlay, "a"))
	require.WithinDuration(t, ends, s.has(orgTwo, "essentialsmonthly@trialing", "nothing was paid yet").TrialEndsAt, 0)

	s.now = s.now.Add(time.Hour)
	s.play("b", orgTwo, "teammonthly", "ACTIVE", ends, phase("prorationPeriod", map[string]any{"originalOfferPhaseType": "FREE_TRIAL"}, replacing("a")))
	require.NoError(t, s.claim(orgTwo, postmovoplans.StoreGooglePlay, "b"))
	s.has(orgTwo, "teammonthly@trialing", "a larger plan for the rest of the trial")

	s.now = s.now.Add(time.Hour)
	s.play("b", orgTwo, "teammonthly", "CANCELED", ends, phase("prorationPeriod", map[string]any{"originalOfferPhaseType": "FREE_TRIAL"}, replacing("a")))
	require.NoError(t, s.googleNotifies("b", nil))
	require.WithinDuration(t, ends, s.has(orgTwo, "teammonthly@trialing", "canceled, but the trial runs on").Subscription.EndsAt, 0)

	s.now = ends
	s.play("b", orgTwo, "teammonthly", "ACTIVE", month, phase("basePrice", map[string]any{}, replacing("a")))
	require.NoError(t, s.googleNotifies("b", nil))
	require.False(t, s.has(orgTwo, "teammonthly@active", "kept after all, and paid").TrialActive)
}

func TestLostNotificationsAreCaughtUp(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	ctx := t.Context()
	month := start.AddDate(0, 1, 0)
	require.NoError(t, s.claim(orgOne, postmovoplans.StoreAppStore, s.apple("100", orgOne, "teammonthly", appleActive, month, nil)))
	s.play("a", orgTwo, "teammonthly", "ACTIVE", month, nil)
	require.NoError(t, s.claim(orgTwo, postmovoplans.StoreGooglePlay, "a"))

	s.now = month.Add(checkAfterEnd + time.Minute)
	s.fake.down = true
	require.NoError(t, s.service.Check(ctx), "a silent store is asked again")
	s.has(orgOne, "teammonthly@active", "no answer is no end")

	s.fake.down = false
	s.now = s.now.Add(checkRetry + time.Minute)
	s.apple("100", orgOne, "teammonthly", 2, month, nil)
	s.fake.gone["a"] = true
	require.NoError(t, s.service.Check(ctx))
	s.has(orgOne, "free", "expired at Apple")
	s.has(orgTwo, "free", "forgotten by Google")
	left, err := s.db.NewSelect().Model((*row)(nil)).Where("check_at IS NOT NULL").Count(ctx)
	require.NoError(t, err)
	require.Zero(t, left, "ended subscriptions are left alone")
}

func TestErrorsDoNotShowThePurchase(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	s.service.google.url = "http://127.0.0.1:1"
	err := s.claim(orgOne, postmovoplans.StoreGooglePlay, "secret-token")
	require.Error(t, err)
	require.NotContains(t, err.Error(), "secret-token")
}

func TestStoresWithoutSettingsSellNothing(t *testing.T) {
	t.Parallel()
	service, err := NewService(nil, postmovoplans.NewService(nil), Config{})
	require.NoError(t, err)
	require.ErrorIs(t, service.Claim(context.Background(), orgOne, postmovoplans.StoreAppStore, "x"), ErrClosed)
	require.ErrorIs(t, service.AppStoreNotification(context.Background(), nil), ErrInvalidNotification)
	require.NoError(t, service.Check(context.Background()))
	offer, err := service.Offer(context.Background(), postmovoplans.Standing{})
	require.NoError(t, err)
	require.Empty(t, offer.Open)

	_, err = NewService(nil, postmovoplans.NewService(nil), Config{AppStoreIssuerID: "only this"})
	require.Error(t, err)
	// Apple's own root is in the binary and is the one that counts.
	root, err := x509.ParseCertificate(appleRootCA)
	require.NoError(t, err)
	require.Equal(t, "Apple Root CA - G3", root.Subject.CommonName)
}

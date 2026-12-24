package postmovostores

import (
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	_ "embed"
	"encoding/asn1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/openpost/backend/internal/services/postmovoplans"
)

// Apple's documentation, read 2026-12-24:
// https://developer.apple.com/documentation/appstoreserverapi
// https://developer.apple.com/documentation/appstoreservernotifications

const (
	appStoreURL        = "https://api.storekit.apple.com"
	appStoreSandboxURL = "https://api.storekit-sandbox.apple.com"
	sandboxEnvironment = "Sandbox"
	liveEnvironment    = "Production"
	maxStoreAnswer     = 4 << 20
)

// appleRootCA is Apple Root CA - G3 from https://www.apple.com/certificateauthority/.
//
//go:embed AppleRootCA-G3.cer
var appleRootCA []byte

// Marks Apple puts in the certificates that sign App Store data.
var (
	appStoreLeafMark         = asn1.ObjectIdentifier{1, 2, 840, 113635, 100, 6, 11, 1}
	appStoreIntermediateMark = asn1.ObjectIdentifier{1, 2, 840, 113635, 100, 6, 2, 1}
)

var errNotSignedByApple = errors.New("not signed by the App Store")

type appStore struct {
	issuerID, keyID string
	key             *ecdsa.PrivateKey
	roots           *x509.CertPool
	liveURL         string
	sandboxURL      string
	client          *http.Client
	now             func() time.Time
}

func newAppStore(config Config, client *http.Client, now func() time.Time) (*appStore, error) {
	if config.AppStoreIssuerID == "" && config.AppStoreKeyID == "" && config.AppStorePrivateKey == "" {
		return nil, nil
	}
	if config.AppStoreIssuerID == "" || config.AppStoreKeyID == "" || config.AppStorePrivateKey == "" {
		return nil, errors.New("the App Store needs the issuer ID, the key ID and the private key")
	}
	// A secret on one line keeps its line breaks as \n.
	key, err := jwt.ParseECPrivateKeyFromPEM([]byte(strings.ReplaceAll(config.AppStorePrivateKey, `\n`, "\n")))
	if err != nil {
		return nil, errors.New("the App Store private key is not a .p8 key")
	}
	store := &appStore{
		issuerID: config.AppStoreIssuerID, keyID: config.AppStoreKeyID, key: key, roots: config.AppStoreRoots,
		liveURL: config.AppStoreURL, sandboxURL: config.AppStoreURL, client: client, now: now,
	}
	if store.liveURL == "" {
		store.liveURL, store.sandboxURL = appStoreURL, appStoreSandboxURL
	}
	if store.roots == nil {
		root, err := x509.ParseCertificate(appleRootCA)
		if err != nil {
			return nil, fmt.Errorf("reading Apple's root certificate: %w", err)
		}
		store.roots = x509.NewCertPool()
		store.roots.AddCert(root)
	}
	return store, nil
}

// milliseconds is a time as Apple writes it.
type milliseconds int64

func (m milliseconds) time() time.Time {
	if m == 0 {
		return time.Time{}
	}
	return time.UnixMilli(int64(m)).UTC()
}

type appleTransaction struct {
	OriginalTransactionID string       `json:"originalTransactionId"`
	BundleID              string       `json:"bundleId"`
	ProductID             string       `json:"productId"`
	Environment           string       `json:"environment"`
	AppAccountToken       string       `json:"appAccountToken"`
	Ownership             string       `json:"inAppOwnershipType"`
	Offer                 string       `json:"offerDiscountType"`
	ExpiresDate           milliseconds `json:"expiresDate"`
	RevocationDate        milliseconds `json:"revocationDate"`
}

type appleRenewal struct {
	OriginalTransactionID string       `json:"originalTransactionId"`
	AutoRenewProductID    string       `json:"autoRenewProductId"`
	AutoRenewStatus       int          `json:"autoRenewStatus"`
	GracePeriodExpires    milliseconds `json:"gracePeriodExpiresDate"`
}

// open checks that Apple signed the text and reads its payload into target.
func (a *appStore) open(signed string, target any) error {
	parts := strings.Split(signed, ".")
	if len(parts) != 3 {
		return errNotSignedByApple
	}
	var header struct {
		Algorithm string   `json:"alg"`
		Chain     []string `json:"x5c"`
	}
	var when struct {
		SignedDate milliseconds `json:"signedDate"`
	}
	if decodePart(parts[0], &header) != nil || decodePart(parts[1], &when) != nil {
		return errNotSignedByApple
	}
	if header.Algorithm != jwt.SigningMethodES256.Alg() || len(header.Chain) != 3 || when.SignedDate == 0 {
		return errNotSignedByApple
	}
	// The chain has to be good when the text was signed: a phone can hand in a
	// purchase signed by a certificate that has ended since.
	signer, err := a.signer(header.Chain, when.SignedDate.time())
	if err != nil {
		return err
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || jwt.SigningMethodES256.Verify(parts[0]+"."+parts[1], signature, signer) != nil {
		return errNotSignedByApple
	}
	if decodePart(parts[1], target) != nil {
		return errNotSignedByApple
	}
	return nil
}

func decodePart(part string, target any) error {
	raw, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, target)
}

func (a *appStore) signer(chain []string, at time.Time) (*ecdsa.PublicKey, error) {
	certificates := make([]*x509.Certificate, 0, len(chain))
	for _, encoded := range chain {
		raw, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return nil, errNotSignedByApple
		}
		certificate, err := x509.ParseCertificate(raw)
		if err != nil {
			return nil, errNotSignedByApple
		}
		certificates = append(certificates, certificate)
	}
	leaf, intermediate := certificates[0], certificates[1]
	if !marked(leaf, appStoreLeafMark) || !marked(intermediate, appStoreIntermediateMark) {
		return nil, errNotSignedByApple
	}
	// The root in the text counts for nothing: only the one built in here does.
	between := x509.NewCertPool()
	between.AddCert(intermediate)
	if _, err := leaf.Verify(x509.VerifyOptions{
		Roots: a.roots, Intermediates: between, CurrentTime: at, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
	}); err != nil {
		return nil, errNotSignedByApple
	}
	key, ok := leaf.PublicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil, errNotSignedByApple
	}
	return key, nil
}

func marked(certificate *x509.Certificate, mark asn1.ObjectIdentifier) bool {
	for _, extension := range certificate.Extensions {
		if extension.Id.Equal(mark) {
			return true
		}
	}
	return false
}

// transaction opens a signed transaction of this app.
func (a *appStore) transaction(signed string) (appleTransaction, error) {
	var transaction appleTransaction
	if err := a.open(signed, &transaction); err != nil {
		return appleTransaction{}, err
	}
	known := transaction.Environment == liveEnvironment || transaction.Environment == sandboxEnvironment
	if transaction.BundleID != AppID || transaction.OriginalTransactionID == "" || !known {
		return appleTransaction{}, errNotSignedByApple
	}
	return transaction, nil
}

// identify names the subscription a signed transaction belongs to.
func (a *appStore) identify(signed string) (reference, error) {
	transaction, err := a.transaction(signed)
	if err != nil {
		return reference{}, err
	}
	return reference{Store: postmovoplans.StoreAppStore, ID: transaction.OriginalTransactionID, Test: transaction.Environment == sandboxEnvironment}, nil
}

// notified names the subscription a notification is about, or nothing for one
// that is about something else.
func (a *appStore) notified(body []byte) (reference, error) {
	var request struct {
		SignedPayload string `json:"signedPayload"`
	}
	if json.Unmarshal(body, &request) != nil {
		return reference{}, errNotSignedByApple
	}
	var notification struct {
		Data struct {
			SignedTransaction string `json:"signedTransactionInfo"`
		} `json:"data"`
	}
	if err := a.open(request.SignedPayload, &notification); err != nil {
		return reference{}, err
	}
	if notification.Data.SignedTransaction == "" {
		return reference{}, nil
	}
	return a.identify(notification.Data.SignedTransaction)
}

func (a *appStore) token() (string, error) {
	now := a.now()
	token := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"iss": a.issuerID, "iat": now.Unix(), "exp": now.Add(5 * time.Minute).Unix(), "aud": "appstoreconnect-v1", "bid": AppID,
	})
	token.Header["kid"] = a.keyID
	return token.SignedString(a.key)
}

// Apple's subscription states.
const (
	appleActive  = 1
	appleRetry   = 3
	appleGrace   = 4
	appleRevoked = 5
)

// appleFreeTrial marks the transaction of a free trial.
const appleFreeTrial = "FREE_TRIAL"

// read asks Apple for the subscription's present state.
func (a *appStore) read(ctx context.Context, ref reference) (state, error) {
	base := a.liveURL
	if ref.Test {
		base = a.sandboxURL
	}
	var answer struct {
		Data []struct {
			Last []struct {
				OriginalTransactionID string `json:"originalTransactionId"`
				Status                int    `json:"status"`
				Transaction           string `json:"signedTransactionInfo"`
				Renewal               string `json:"signedRenewalInfo"`
			} `json:"lastTransactions"`
		} `json:"data"`
	}
	token, err := a.token()
	if err != nil {
		return state{}, fmt.Errorf("signing the App Store request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/inApps/v1/subscriptions/"+url.PathEscape(ref.ID), nil)
	if err != nil {
		return state{}, err
	}
	request.Header.Set("Authorization", "Bearer "+token)
	if err := call(a.client, request, &answer); err != nil {
		return state{}, fmt.Errorf("asking the App Store: %w", err)
	}
	for _, group := range answer.Data {
		for _, last := range group.Last {
			if last.OriginalTransactionID != ref.ID {
				continue
			}
			transaction, err := a.transaction(last.Transaction)
			if err != nil {
				return state{}, err
			}
			var renewal appleRenewal
			if err := a.open(last.Renewal, &renewal); err != nil {
				return state{}, err
			}
			return appleState(ref, last.Status, transaction, renewal), nil
		}
	}
	return state{}, errUnknownPurchase
}

func appleState(ref reference, status int, transaction appleTransaction, renewal appleRenewal) state {
	current := state{
		reference: ref, Organization: transaction.AppAccountToken, ProductID: transaction.ProductID,
		Status: statusExpired, PaidUntil: transaction.ExpiresDate.time(), Renews: renewal.AutoRenewStatus == 1,
		Shared: transaction.Ownership != "" && transaction.Ownership != "PURCHASED",
	}
	current.Test = transaction.Environment == sandboxEnvironment
	switch status {
	case appleActive:
		current.Status = statusActive
		if transaction.Offer == appleFreeTrial {
			current.Status = statusTrialing
		}
	case appleGrace:
		current.Status = statusPastDue
		if until := renewal.GracePeriodExpires.time(); !until.IsZero() {
			current.PaidUntil = until
		}
	case appleRetry:
		// Without a grace period Apple gives no access while it retries.
		current.Status = statusOnHold
	case appleRevoked:
		current.Status = statusRevoked
	}
	if transaction.RevocationDate != 0 {
		current.Status = statusRevoked
	}
	if current.Renews && renewal.AutoRenewProductID != transaction.ProductID {
		current.NextProductID = renewal.AutoRenewProductID
	}
	return current
}

// call sends a request to a store and reads its JSON answer.
func call(client *http.Client, request *http.Request, target any) error {
	response, err := client.Do(request)
	if err != nil {
		// The address holds the purchase, which must not reach a log.
		if failed := (*url.Error)(nil); errors.As(err, &failed) {
			err = failed.Err
		}
		return err
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxStoreAnswer))
	if err != nil {
		return err
	}
	switch {
	case response.StatusCode == http.StatusGone:
		return errPurchaseGone
	case response.StatusCode == http.StatusNotFound, response.StatusCode == http.StatusBadRequest:
		return errUnknownPurchase
	case response.StatusCode < 200 || response.StatusCode > 299:
		return fmt.Errorf("answer %d", response.StatusCode)
	case target == nil:
		return nil
	}
	return json.Unmarshal(body, target)
}

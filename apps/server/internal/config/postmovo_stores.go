package config

import "strings"

// Environment variables of the phone stores that sell the plans. A store whose
// variables are missing sells nothing.
const (
	// PostmovoAppStoreIssuerIDEnv, ...KeyIDEnv and ...PrivateKeyEnv are an
	// In-App Purchase key of App Store Connect; the last is the .p8 file's text.
	PostmovoAppStoreIssuerIDEnv   = "POSTMOVO_APP_STORE_ISSUER_ID"
	PostmovoAppStoreKeyIDEnv      = "POSTMOVO_APP_STORE_KEY_ID"
	PostmovoAppStorePrivateKeyEnv = "POSTMOVO_APP_STORE_PRIVATE_KEY"
	// PostmovoGooglePlayServiceAccountEnv is the JSON key of the service account
	// that reads purchases.
	PostmovoGooglePlayServiceAccountEnv = "POSTMOVO_GOOGLE_PLAY_SERVICE_ACCOUNT"
	// PostmovoGooglePlayPushAccountEnv is the address of the service account that
	// Pub/Sub signs Google Play's notifications as.
	PostmovoGooglePlayPushAccountEnv = "POSTMOVO_GOOGLE_PLAY_PUSH_ACCOUNT"
	// PostmovoStoreTestOrganizationsEnv lists the organization ids that may use
	// sandbox and test purchases: the store reviewers' and PostMovo's own.
	PostmovoStoreTestOrganizationsEnv = "POSTMOVO_STORE_TEST_ORGANIZATIONS"
)

// PostmovoStores holds the settings of the App Store and Google Play.
type PostmovoStores struct {
	AppStoreIssuerID, AppStoreKeyID, AppStorePrivateKey string
	GooglePlayServiceAccount, GooglePlayPushAccount     string
	TestOrganizations                                   []string
}

func loadPostmovoStores() PostmovoStores {
	read := func(name string) string { return strings.TrimSpace(getEnvDefault(name, "")) }
	return PostmovoStores{
		AppStoreIssuerID: read(PostmovoAppStoreIssuerIDEnv), AppStoreKeyID: read(PostmovoAppStoreKeyIDEnv),
		AppStorePrivateKey:       read(PostmovoAppStorePrivateKeyEnv),
		GooglePlayServiceAccount: read(PostmovoGooglePlayServiceAccountEnv),
		GooglePlayPushAccount:    read(PostmovoGooglePlayPushAccountEnv),
		TestOrganizations:        lowerList(getEnvDefault(PostmovoStoreTestOrganizationsEnv, "")),
	}
}

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/ai"
	apiroutes "github.com/openpost/backend/internal/api"
	"github.com/openpost/backend/internal/api/handlers"
	apimiddleware "github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/bundledpg"
	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/config"
	"github.com/openpost/backend/internal/connectors"
	"github.com/openpost/backend/internal/database"
	"github.com/openpost/backend/internal/imageprepare"
	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/memes"
	"github.com/openpost/backend/internal/netguard"
	operationallogging "github.com/openpost/backend/internal/operational/logging"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/queue"
	"github.com/openpost/backend/internal/services/accountavatar"
	"github.com/openpost/backend/internal/services/accountfeatures"
	accountpreflightservice "github.com/openpost/backend/internal/services/accountpreflight"
	"github.com/openpost/backend/internal/services/accountprovisioning"
	"github.com/openpost/backend/internal/services/aiusage"
	analyticsservice "github.com/openpost/backend/internal/services/analytics"
	"github.com/openpost/backend/internal/services/apitokens"
	"github.com/openpost/backend/internal/services/auth"
	"github.com/openpost/backend/internal/services/botingress"
	cliauth "github.com/openpost/backend/internal/services/cli_auth"
	"github.com/openpost/backend/internal/services/contentfreshness"
	"github.com/openpost/backend/internal/services/contentreview"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/discordpresence"
	"github.com/openpost/backend/internal/services/emailchange"
	"github.com/openpost/backend/internal/services/emailverification"
	"github.com/openpost/backend/internal/services/encryptionrotation"
	engagementservice "github.com/openpost/backend/internal/services/engagement"
	"github.com/openpost/backend/internal/services/entitlements"
	"github.com/openpost/backend/internal/services/externalapps"
	"github.com/openpost/backend/internal/services/externalwebhooks"
	"github.com/openpost/backend/internal/services/identity"
	"github.com/openpost/backend/internal/services/imagecaption"
	"github.com/openpost/backend/internal/services/mastodonapps"
	"github.com/openpost/backend/internal/services/mcpoauth"
	"github.com/openpost/backend/internal/services/mediaanalysis"
	"github.com/openpost/backend/internal/services/medialifecycle"
	"github.com/openpost/backend/internal/services/mediasigner"
	"github.com/openpost/backend/internal/services/mediastore"
	"github.com/openpost/backend/internal/services/memegeneration"
	"github.com/openpost/backend/internal/services/mfa"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/openpost/backend/internal/services/organizationownership"
	"github.com/openpost/backend/internal/services/passwordmail"
	"github.com/openpost/backend/internal/services/planningruns"
	"github.com/openpost/backend/internal/services/postgeneration"
	postimportservice "github.com/openpost/backend/internal/services/postimport"
	"github.com/openpost/backend/internal/services/postmovobilling"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/services/postmovopostdelete"
	"github.com/openpost/backend/internal/services/providerinbox"
	"github.com/openpost/backend/internal/services/providerreadiness"
	"github.com/openpost/backend/internal/services/proxyauth"
	"github.com/openpost/backend/internal/services/publicationbuilder"
	"github.com/openpost/backend/internal/services/publicationdiscovery"
	"github.com/openpost/backend/internal/services/publicationpreflight"
	"github.com/openpost/backend/internal/services/publicurl"
	"github.com/openpost/backend/internal/services/publisher"
	"github.com/openpost/backend/internal/services/publishingconnections"
	"github.com/openpost/backend/internal/services/ratelimit"
	"github.com/openpost/backend/internal/services/sessions"
	"github.com/openpost/backend/internal/services/sourcecontext"
	telegramservice "github.com/openpost/backend/internal/services/telegram"
	"github.com/openpost/backend/internal/services/tokenmanager"
	"github.com/openpost/backend/internal/services/trackedlinks"
	"github.com/openpost/backend/internal/services/usage"
	"github.com/openpost/backend/internal/services/videoprocessing"
	"github.com/openpost/backend/internal/services/workspaceteam"
	"github.com/openpost/backend/internal/services/workspacewebhooks"
	"github.com/openpost/backend/internal/services/youtubeprofile"
)

var version = "dev"
var commit = "unknown"

const (
	processShutdownTimeout    = 10 * time.Second
	workerCancellationReserve = 3 * time.Second
	encryptionRotationTimeout = 15 * time.Minute

	// databaseDriver is reported in status output.
	databaseDriver = "postgres"
)

func newWorkerID() string {
	return "worker-" + uuid.NewString()
}

//nolint:gocyclo
func main() {
	if handled, err := imageprepare.RunWorker(os.Args[1:], os.Stdin, os.Stdout); handled {
		if err != nil {
			os.Exit(1)
		}
		return
	}

	runtimeLogger := operationallogging.New(os.Stdout, "openpost", runningBuildRevision())
	slog.SetDefault(runtimeLogger.Slog())
	log.SetFlags(0)
	log.SetOutput(runtimeLogger.LegacyWriter())

	command, commandErr := parseProcessCommand(os.Args[1:])
	if commandErr != nil {
		log.Fatal(commandErr)
	}
	if command.showHelp {
		fmt.Println(processUsage)
		return
	}
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()
	cfg.BundledPostgres = strings.TrimSpace(cfg.DatabaseURL) == "" && bundledpg.Available()
	if command.checkConfig {
		runCheckConfigCommand(cfg)
		return
	}

	if err := cfg.ValidateEncryptionKeyring(); err != nil {
		fatal(err)
	}
	if command.rotateEncryptionKey && cfg.EncryptionKeyID == "" {
		fatal("rotate-encryption-key requires an explicit OPENPOST_ENCRYPTION_KEY_ID")
	}
	if command.role == processRoleMigrate || command.role == processRoleMaintenance {
		if err := cfg.ValidateRuntime(); err != nil {
			fatal(err)
		}
	}

	db, closeDatabase := openApplicationDatabase(cfg, command)

	if command.role == processRoleMigrate {
		reportMigrationStatus()
		closeDatabase()
		return
	}

	if command.grantAdminEmail != "" {
		runGrantAdminCommand(db, command.grantAdminEmail, closeDatabase)
		closeDatabase()
		return
	}

	if command.createAccount != nil {
		runCreateAccountCommand(db, cfg.JWTSecret, command.createAccount, closeDatabase)
		closeDatabase()
		return
	}

	tokenEncryptor := buildTokenEncryptor(cfg, closeDatabase)

	if command.rotateEncryptionKey {
		runKeyRotationCommand(db, tokenEncryptor, closeDatabase)
		closeDatabase()
		return
	}

	if err := cfg.ValidateRuntime(); err != nil {
		fatal(err)
	}
	allowedPrivateNetworks, err := cfg.AllowedPrivateNetworks()
	if err != nil {
		fatal(err)
	}
	netguard.AllowPrivateNetworks(allowedPrivateNetworks)
	readiness := apiroutes.NewReadiness()
	e := echo.New()
	apimiddleware.UseTrustedProxies(e, cfg.TrustedProxyCIDRs)
	linkConfig := trackedlinks.Config{SharedHost: cfg.LinkSharedHost, CNAME: cfg.LinkCNAME}
	if command.role.runsWeb() {
		closeLinks, linkErr := trackedlinks.RegisterRedirects(e, db, linkConfig, cfg.LinkCountryDB, cfg.PublicURL, cfg.FrontendURL, cfg.UploadURL, cfg.MediaURL, cfg.PostmovoMCPURL)
		if linkErr != nil {
			fatal(linkErr)
		}
		defer closeLinks()
		e.Pre(handlers.MCPHost(cfg.PostmovoMCPURL))
	}
	e.Server.ReadHeaderTimeout = 15 * time.Second
	e.Server.IdleTimeout = 60 * time.Second
	e.Use(middleware.RequestID())
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogLatency:      true,
		LogRemoteIP:     true,
		LogMethod:       true,
		LogURIPath:      true,
		LogRoutePath:    true,
		LogRequestID:    true,
		LogUserAgent:    true,
		LogStatus:       true,
		LogError:        true,
		LogResponseSize: true,
		HandleError:     true,
		LogValuesFunc: func(c echo.Context, values middleware.RequestLoggerValues) error {
			route := normalizedRequestRoute(values.RoutePath)
			runtimeLogger.Info(
				"http_request",
				"method", values.Method,
				"path", values.URIPath,
				"route", route,
				"consumer", requestConsumerClass(route, values.UserAgent, c.Request().Header.Get("X-OpenPost-Client")),
				"status", values.Status,
				"latency_ms", values.Latency.Milliseconds(),
				"bytes_out", values.ResponseSize,
				"remote_ip", values.RemoteIP,
				"request_id", values.RequestID,
				"error", values.Error,
			)
			return nil
		},
	}))
	e.Use(middleware.Recover())
	e.Use(middleware.Secure())
	e.Use(apimiddleware.PrivateResponsesByDefault())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     cfg.CORSOrigins,
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAuthorization, "MCP-Protocol-Version", "Mcp-Session-Id", "Last-Event-ID", "X-OpenPost-Client"},
		AllowCredentials: true,
	}))
	e.HTTPErrorHandler = handlers.ProblemHTTPErrorHandler(e.DefaultHTTPErrorHandler)

	authService := auth.NewService(cfg.JWTSecret)
	if cfg.ProxyAuthSecret != "" {
		e.Use(proxyauth.NewMiddleware(db, authService, proxyauth.Config{
			SharedSecret:  cfg.ProxyAuthSecret,
			WorkspaceName: cfg.ProxyAuthWorkspaceName,
		}))
	}
	googleIssuer := ""
	googleClientID := cfg.GoogleAuthClientID
	if cfg.SupabaseAuthURL != "" {
		// Supabase holds the Google client; the stored row still needs an ID.
		googleClientID = "supabase"
	}
	if googleClientID != "" {
		googleIssuer = "https://accounts.google.com"
	}
	firstPartyIdentityProviders := []identity.EnvironmentProviderConfig{{
		ID:           identity.GoogleProviderID,
		Source:       "first_party",
		Issuer:       googleIssuer,
		ClientID:     googleClientID,
		ClientSecret: cfg.GoogleAuthClientSecret,
		Name:         "Google",
		Scopes:       []string{"openid", "profile", "email"},
		JITEnabled:   true,
	}}
	identityService := identity.NewService(db, tokenEncryptor, identity.Config{
		PublicURL:                    cfg.PublicURL,
		RegistrationsDisabled:        cfg.DisableRegistrations,
		RegistrationsClosedByDefault: cfg.RegistrationsClosedByDefault(),
		Environment: identity.EnvironmentProviderConfig{
			Issuer:            cfg.OIDCIssuer,
			ClientID:          cfg.OIDCClientID,
			ClientSecret:      cfg.OIDCClientSecret,
			Name:              cfg.OIDCName,
			Scopes:            cfg.OIDCScopes,
			JITEnabled:        cfg.OIDCJITEnabled,
			BootstrapSubjects: cfg.OIDCBootstrapAllowlist,
		},
		FirstParty: firstPartyIdentityProviders,
		Supabase: identity.SupabaseConfig{
			URL:            cfg.SupabaseAuthURL,
			PublishableKey: cfg.SupabaseAuthPublishableKey,
		},
	})
	if err := identityService.SyncEnvironmentProvider(context.Background()); err != nil {
		log.Printf("OIDC provider configuration is unavailable: %v", err)
	}
	if _, err := identityService.ApplyBreakGlassEmails(context.Background(), cfg.OIDCBreakGlassEmails); err != nil {
		log.Printf("Failed to apply SSO break-glass account configuration: %v", err)
	}
	apiTokenService := apitokens.NewService(db)
	sessionService := sessions.NewService(db)
	entitlementService := entitlements.Service(entitlements.NewSelfHostedService())
	// PostMovo fork: an instance that sells plans checks limits against them.
	if cfg.PostmovoPlans {
		entitlementService = postmovoplans.NewService(db)
	}
	authenticator := apimiddleware.NewCompositeServiceWithSessions(authService, apiTokenService, sessionService)
	// PostMovo fork: an instance that sells plans meters API key requests.
	if plans, ok := entitlementService.(*postmovoplans.Service); ok {
		authenticator.WithAPIUsage(plans)
	}
	cliAuthService := cliauth.NewService(db, apiTokenService)
	mcpOAuthService := mcpoauth.NewService(db, apiTokenService)
	externalApplicationService := externalapps.NewService(db, apiTokenService, cfg.PublicURL)
	externalApplicationService.SetDynamicRegistrationEnabled(cfg.OAuthDCR)
	externalWebhookService := externalwebhooks.NewService(db, tokenEncryptor)
	mediaSigner := mediasigner.New(cfg.MediaSigningKey)
	mfaService, err := mfa.NewService("PostMovo", mfa.RelyingPartyConfig{
		Name:    "PostMovo",
		ID:      cfg.WebAuthnRPID,
		Origins: []string{cfg.PublicURL},
	})
	if err != nil {
		fatal(err)
	}
	var authMailSender passwordmail.Sender
	switch cfg.EmailProvider {
	case "smtp":
		authMailSender, err = passwordmail.NewSMTPSender(passwordmail.SMTPConfig{
			Host:       cfg.SMTPHost,
			Port:       cfg.SMTPPort,
			Username:   cfg.SMTPUsername,
			Password:   cfg.SMTPPassword,
			From:       cfg.EmailFrom,
			TLSMode:    cfg.SMTPTLSMode,
			ServerName: cfg.SMTPServerName,
		})
	case "resend":
		authMailSender, err = passwordmail.NewResendSender(passwordmail.ResendConfig{
			APIKey: cfg.ResendAPIKey,
			From:   cfg.EmailFrom,
			AppURL: cfg.PublicURL,
		})
	case "cloudflare":
		authMailSender, err = passwordmail.NewCloudflareSender(passwordmail.CloudflareConfig{
			AccountID: cfg.CloudflareEmailAccountID,
			APIToken:  cfg.CloudflareEmailAPIToken,
			From:      cfg.EmailFrom,
			AppURL:    cfg.PublicURL,
		})
	}
	if err != nil {
		fatalf("authentication email configuration is invalid: %v", err)
	}
	emailVerificationService := emailverification.NewService(db, emailverification.Config{
		Secret:                cfg.JWTSecret,
		PromoteFirstVerified:  true,
		RegistrationsDisabled: cfg.DisableRegistrations,
	})
	emailChangeService := emailchange.NewService(db, emailchange.Config{Secret: cfg.JWTSecret})
	tokenManager := tokenmanager.NewTokenManager(db, tokenEncryptor)
	usageService := usage.NewService(db)
	publishSvc := publisher.NewService(db, tokenManager)
	publishSvc.SetMediaStateEncryptor(tokenEncryptor)
	publishSvc.SetConnectionPublisher(publishingconnections.NewPublisherResolver(db, tokenEncryptor, cfg.Zernio))
	publishSvc.SetUsage(usageService)
	publishSvc.SetEntitlement(entitlementService)
	publishSvc.SetDisableLinkedInThreadReplies(cfg.DisableLinkedInThreadReplies)
	publishSvc.SetMediaSigner(mediaSigner)
	if cfg.MediaURL != "" && !strings.HasPrefix(cfg.MediaURL, "/") {
		publishSvc.SetPublicMediaURL(cfg.MediaURL)
	}

	mastodonAppService := mastodonapps.NewService(db, tokenEncryptor, mastodonapps.Options{
		RedirectURI: cfg.MastodonRedirectURI,
		Website:     cfg.PublicURL,
	})

	dynamicMastodonApps, err := mastodonAppService.ListActiveAppConfigs(context.Background())
	if err != nil {
		fatalf("failed to load dynamic mastodon app registry from database: %v", err)
	}
	if len(dynamicMastodonApps) > 0 {
		log.Printf("Loaded %d dynamic mastodon app config(s) from database", len(dynamicMastodonApps))
	}
	// Direct and file-backed environment values are the operator-owned layer
	// and remain authoritative over registered Mastodon servers.
	providerAppConfigs := platform.MergeAppConfigs(dynamicMastodonApps, cfg.ProviderApps...)
	botIngressService := botingress.New(db, []byte("openpost:bot-connection:v1:"+cfg.JWTSecret))
	var telegramConnectionService *telegramservice.Service
	for _, app := range providerAppConfigs {
		app = platform.NormalizeAppConfig(app)
		if app.Provider != "telegram" || app.ConnectionMode != platform.ConnectionModeBot {
			continue
		}
		telegramConnectionService = telegramservice.NewService(
			db,
			telegramservice.NewHTTPBotAPI(app.BotToken, nil),
			app.BotUsername,
			app.WebhookSecret,
		)
		if err := botIngressService.RegisterProcessor("telegram", telegramConnectionService); err != nil {
			fatal("failed to register Telegram ingress processor")
		}
		// The same credential-safe boundary owns Telegram publishing. The
		// instance bot token never enters a Workspace SocialAccount or job.
		publishSvc.SetProvider(capabilities.ProviderTelegram, telegramConnectionService)
		break
	}
	const providerEnvironment = providerreadiness.ProviderEnvironmentDevelopment
	providerConfigurationCatalog, err := providerreadiness.NewConfigurationCatalog(
		providerreadiness.RuntimeApps(dynamicMastodonApps, providerreadiness.ConfigurationSourceDynamic, providerEnvironment),
		providerreadiness.OperatorRuntimeApps(cfg.ProviderApps, providerEnvironment),
	)
	if err != nil {
		fatalf("failed to build provider readiness configuration: %v", err)
	}
	providerReadinessService := providerreadiness.NewService(
		providerreadiness.NewRepository(db),
		providerreadiness.ServiceOptions{
			ZernioKeyFingerprint:         cfg.Zernio.Fingerprint(),
			Configurations:               providerConfigurationCatalog,
			CurrentRevision:              runningBuildRevision(),
			DisabledProviders:            cfg.DisabledProviders,
			DynamicRegistrationProviders: []string{capabilities.ProviderMastodon, capabilities.ProviderPixelfed},
			DefaultControl:               providerreadiness.RuntimeControlStateEnabled,
		},
	)
	if telegramConnectionService != nil {
		telegramConnectionService.SetProviderReadiness(providerReadinessService)
	}
	if command.role.runsWeb() && telegramConnectionService != nil {
		configureCtx, cancelConfigure := context.WithTimeout(context.Background(), 15*time.Second)
		if err := telegramConnectionService.ConfigureWebhook(configureCtx, cfg.PublicURL); err != nil {
			cancelConfigure()
			if errors.Is(err, telegramservice.ErrProviderUnavailable) {
				log.Printf("Telegram webhook registration skipped: provider readiness is unavailable")
			} else {
				fatal("failed to configure Telegram webhook")
			}
		} else {
			cancelConfigure()
		}
	}
	providers, providerEntries, err := platform.BuildAdapterRegistry(providerAppConfigs, platform.RegistryOptions{
		LinkedInAuthMode:              cfg.LinkedInAuthMode,
		DisableLinkedInThreadReplies:  cfg.DisableLinkedInThreadReplies,
		EnableLinkedInOrganizations:   cfg.EnableLinkedInOrganizations,
		EnableLinkedInMemberReads:     cfg.EnableLinkedInMemberReads,
		EnableLinkedInMemberAnalytics: cfg.EnableLinkedInMemberAnalytics,
		DisableTikTokDisplayAPI:       cfg.DisableTikTokDisplayAPI,
		DisableTikTokDirectPost:       cfg.DisableTikTokDirectPost,
		DisableTikTokInboxUpload:      cfg.DisableTikTokInboxUpload,
		TikTokDirectPostInReview:      cfg.PostmovoNetworkReview.TikTokDirectPost,
		TikTokReviewWorkspaces:        cfg.PostmovoNetworkReview.Workspaces,
	})
	if err != nil {
		fatalf("failed to build provider app registry: %v", err)
	}
	blueskyPDSEntries, err := blueskyPDSRegistryEntries(context.Background(), db, providers)
	if err != nil {
		fatalf("failed to load bluesky PDS registry from database: %v", err)
	}
	for _, entry := range blueskyPDSEntries {
		providers[entry.Key] = entry.Adapter
	}
	providerEntries = append(providerEntries, blueskyPDSEntries...)
	fediverseInstanceEntries, err := fediverseInstanceRegistryEntries(context.Background(), db, providers)
	if err != nil {
		fatalf("failed to load fediverse instance registry from database: %v", err)
	}
	for _, entry := range fediverseInstanceEntries {
		providers[entry.Key] = entry.Adapter
	}
	providerEntries = append(providerEntries, fediverseInstanceEntries...)
	connectorConfig, err := connectors.LoadConfig(cfg.ConnectorsFile)
	if err != nil {
		fatalf("failed to load connector configuration: %v", err)
	}
	connectorRegistry, err := connectors.NewRegistry(context.Background(), connectorConfig, connectors.RegistryOptions{})
	if err != nil {
		fatalf("failed to initialize connector registry: %v", err)
	}
	connectorStore := connectors.NewStore(db)
	if err := connectorStore.SyncRegistry(context.Background(), connectorRegistry); err != nil {
		fatalf("failed to synchronize connector registry: %v", err)
	}
	for _, entry := range connectorRegistry.All() {
		log.Printf("Loaded connector installation %s: %s", entry.InstallationID, entry.Status)
	}
	publishSvc.SetConnectorRegistry(connectorRegistry, connectorStore)
	if cfg.XMonthlyBudgetMicrousd > 0 {
		if _, xEnabled := providers[usage.ProviderX]; xEnabled {
			if err := usageService.SetProviderCostPolicy(usage.NewXProviderCostPolicy(
				cfg.XMonthlyBudgetMicrousd,
				cfg.XPostCreateCostMicrousd,
				cfg.XPostCreateWithURLCostMicrousd,
			)); err != nil {
				fatalf("X provider cost configuration is invalid: %v", err)
			}
			now := time.Now().UTC()
			if err := usageService.ReconcileProviderCosts(context.Background(), now); err != nil {
				fatalf("failed to reconcile current provider cost counters: %v", err)
			}
			if cfg.ProviderUsageRetentionDays > 0 {
				cutoff := now.AddDate(0, 0, -cfg.ProviderUsageRetentionDays)
				if openPeriod := usage.MonthStart(now); cutoff.After(openPeriod) {
					cutoff = openPeriod
				}
				if _, err := usageService.PruneProviderUsageEvents(context.Background(), cutoff, 1000); err != nil {
					log.Printf("Failed to prune provider usage events: %v", err)
				}
				if _, err := usageService.PruneProviderUsageReservations(context.Background(), cutoff, 1000); err != nil {
					log.Printf("Failed to prune provider usage reservations: %v", err)
				}
			}
		}
	}
	for _, entry := range providerEntries {
		log.Printf("Registered provider adapter: %s", entry.Key)
	}
	publishSvc.SetProviderReadiness(providerReadinessService)

	youtubeProfileService := youtubeprofile.NewService(db, tokenManager, nil)
	analyticsService := analyticsservice.NewService(db, tokenManager)
	analyticsService.SetCursorSigningKey(cfg.JWTSecret)
	analyticsService.SetUsage(usageService)
	analyticsService.SetProviderReadiness(providerReadinessService)
	if telegramConnectionService != nil {
		analyticsService.SetExternalSource(capabilities.ProviderTelegram, telegramConnectionService)
	}
	postImportService := postimportservice.NewService(db, tokenManager)
	notificationService := notifications.NewService(db, notifications.Options{
		EmailDelivery: authMailSender, Encryptor: tokenEncryptor, PublicURL: cfg.PublicURL,
	})
	tokenManager.SetNotifications(notificationService)
	accountPreflightService := accountpreflightservice.NewService(db, tokenManager, notificationService)
	publishSvc.SetNotificationService(notificationService)
	engagementService := engagementservice.NewService(db, tokenManager, notificationService)
	postDeleteService := postmovopostdelete.New(db, tokenManager)
	engagementService.SetXDailyReadBudget(cfg.XEngagementDailyReadBudget)
	inboxIngress := providerinbox.NewService(db, tokenEncryptor, engagementService.RefreshFromWebhook)
	registerRuntimeProvider := func(name string, adapter platform.Adapter) {
		tokenManager.SetProvider(name, adapter)
		publishSvc.SetProvider(name, adapter)
		youtubeProfileService.SetProvider(name, adapter)
		analyticsService.SetProvider(name, adapter)
		postImportService.SetProvider(name, adapter)
		if engagementAdapter, ok := adapter.(platform.EngagementAdapter); ok {
			engagementService.SetProvider(name, engagementAdapter)
		}
		if activityAdapter, ok := adapter.(platform.AccountActivityAdapter); ok {
			engagementService.SetActivityProvider(name, activityAdapter)
		}
		postDeleteService.SetProvider(name, adapter)
		accountPreflightService.SetProvider(name, adapter)
	}
	for name, adapter := range providers {
		registerRuntimeProvider(name, adapter)
	}
	if telegramConnectionService != nil {
		postDeleteService.SetProvider(capabilities.ProviderTelegram, telegramConnectionService)
	}
	storage, err := mediastore.New(context.Background(), mediastore.Config{
		Driver:    cfg.StorageDriver,
		LocalPath: cfg.MediaPath,
		BaseURL:   cfg.MediaURL,
		S3: mediastore.S3Config{
			Endpoint:        cfg.S3Endpoint,
			Region:          cfg.S3Region,
			Bucket:          cfg.S3Bucket,
			AccessKeyID:     cfg.S3AccessKeyID,
			SecretAccessKey: cfg.S3SecretAccessKey,
			PublicBaseURL:   cfg.S3PublicBaseURL,
			ForcePathStyle:  cfg.S3ForcePathStyle,
		},
	})
	if err != nil {
		fatalf("failed to initialize media storage: %v", err)
	}
	publishSvc.SetStorage(storage)
	youtubeProfileService.SetAvatarCache(accountavatar.New(storage))
	publicMediaVerifier := publicurl.NewMediaVerifier(cfg.MediaURL, storage, mediaSigner)
	videoProcessingService := videoprocessing.NewService(db, storage, mediaanalysis.FFmpegAnalyzer{})
	mediaHandler := handlers.NewMediaHandler(db, storage, authService, authenticator, mediaSigner)
	mediaHandler.SetEntitlement(entitlementService)
	mediaHandler.SetPublicMediaVerifier(publicMediaVerifier)
	mediaHandler.SetVideoProcessor(videoProcessingService)
	profileHandler := handlers.NewProfileHandler(db, authenticator, storage)

	var imageGenerator ai.Generator
	var decisionGenerator interface {
		ai.Decider
		ai.Evaluator
	}
	var contentGenerator ai.Generator
	if cfg.AIAPIKey != "" {
		imageConfig, contentConfig := openRouterConfigs(cfg)
		imageGenerator, err = ai.NewOpenRouter(imageConfig)
		if err != nil {
			fatalf("failed to initialize OpenRouter image generator: %v", err)
		}
		contentGenerator, err = ai.NewOpenRouter(contentConfig)
		if err != nil {
			fatalf("failed to initialize OpenRouter text generator: %v", err)
		}
		if decisionConfig, enabled := openRouterDecisionConfig(cfg); enabled {
			decisions, err := ai.NewOpenRouter(decisionConfig)
			if err != nil {
				fatalf("failed to initialize AI decisions: %v", err)
			}
			decisionGenerator = decisions
			engagementService.SetCommentTriage(decisions, cfg.EffectiveDecisionModel())
			log.Printf(
				"AI decisions enabled with model %s provider %s zero_data_retention=%t",
				cfg.EffectiveDecisionModel(),
				decisionConfig.Provider,
				decisionConfig.RequireZDR,
			)
		}
	}

	evaluator, _ := decisionGenerator.(ai.Evaluator)
	contentChecks := contentreview.Checker{Evaluator: evaluator, Model: cfg.EffectiveDecisionModel(), Usage: aiusage.NewService(db)}
	freshness := contentfreshness.NewService(db, evaluator, cfg.EffectiveDecisionModel())
	analyticsService.SetFreshness(freshness)
	var imageCaptioner imagecaption.Captioner
	var postBuilder postgeneration.Builder
	if imageGenerator != nil {
		imageCaptioner, err = imagecaption.New(imageGenerator, cfg.ImageCaptionModel)
		if err != nil {
			fatalf("failed to initialize automatic image captioning: %v", err)
		}
		log.Printf(
			"Automatic image captioning enabled with model %s provider %s zero_data_retention=%t",
			cfg.ImageCaptionModel,
			cfg.ImageCaptionProvider,
			cfg.ImageCaptionRequireZDR,
		)
	}
	if contentGenerator != nil {
		posts, err := postgeneration.New(contentGenerator, cfg.TextGenerationModel)
		if err != nil {
			fatalf("failed to initialize AI post builder: %v", err)
		}
		postBuilder = posts
		log.Printf(
			"AI post builder enabled with model %s provider %s zero_data_retention=%t",
			cfg.TextGenerationModel,
			cfg.ContentAIProvider,
			cfg.ContentAIRequireZDR,
		)
	}

	var publicSourceLoader sourcecontext.Loader
	var publicationBuilderApplication *publicationbuilder.Application
	var publicationBuilderService *publicationbuilder.Service
	var publicationDiscoveryService publicationdiscovery.Discoverer
	if contentGenerator != nil {
		publicSourceLoader, err = sourcecontext.New(sourcecontext.Config{})
		if err != nil {
			fatalf("failed to initialize public source loader: %v", err)
		}
		publicationBuilderService, err = publicationbuilder.New(contentGenerator, publicationbuilder.Config{Model: cfg.TextGenerationModel, Timeout: publicationBuilderTimeout, Decisions: contentChecks})
		if err != nil {
			fatalf("failed to initialize publication builder: %v", err)
		}
		publicationBuilderApplication, err = publicationbuilder.NewApplication(
			db,
			publicationBuilderService,
			publicationbuilder.ApplicationConfig{
				Model:        cfg.TextGenerationModel,
				SourceLoader: publicSourceLoader,
				AssetLoader:  publicationbuilder.NewMediaAssetLoader(db, storage),
			},
		)
		if err != nil {
			fatalf("failed to initialize durable publication builder: %v", err)
		}
		publicationDiscoveryService, err = publicationdiscovery.New(contentGenerator, publicationdiscovery.Config{
			Model:        cfg.TextGenerationModel,
			SourceLoader: publicSourceLoader,
		})
		if err != nil {
			fatalf("failed to initialize publication discovery: %v", err)
		}
	}

	planningRuns := planningruns.New(db)
	if publicationBuilderService != nil {
		planningRuns.Register(planningruns.KindAngles, publicationbuilder.AnglePlanExecutor(publicationBuilderApplication, publicationBuilderService), "AI directions could not be created. Try again.")
	}
	if publicationDiscoveryService != nil {
		planningRuns.Register(planningruns.KindDiscovery, publicationdiscovery.RunExecutor(publicationDiscoveryService), "Publication discovery failed.")
	}

	var memeProvider memes.Provider
	var memeSuggester memegeneration.Suggester
	if cfg.MemeGeneratorEnabled {
		memeProvider, err = memes.NewBuiltinProvider()
		if err != nil {
			fatalf("failed to initialize built-in meme catalog: %v", err)
		}
		if contentGenerator != nil {
			memeService, err := memegeneration.New(contentGenerator, cfg.MemeGenerationModel)
			if err != nil {
				fatalf("failed to initialize AI meme suggestions: %v", err)
			}
			memeService.SetTemplateProvider(memeProvider)
			memeService.SetContentReview(contentChecks)
			memeSuggester = memeService
			log.Printf("AI meme suggestions enabled with model %s", cfg.MemeGenerationModel)
		}
		log.Printf("Meme generator enabled with renderer %s", memeProvider.Key())
	}

	if publicationBuilderService != nil {
		publicationBuilderService.SetMemeProvider(memeProvider)
	}
	// One renderer serves editor previews, exports and headless build commits.
	templateRenderer := handlers.NewScreenshotTemplateRenderer(db, storage, mediaHandler)
	if publicationBuilderApplication != nil {
		publicationBuilderApplication.SetVisualRenderer(templateRenderer)
	}

	organizationOwnershipService := organizationownership.NewService(db, notificationService, identityService)
	features := accountfeatures.NewService(db, providers, &accountfeatures.EntitlementPlanPolicy{Entitlements: entitlementService})
	if telegramConnectionService != nil {
		features.SetAnalyticsSource(capabilities.ProviderTelegram, telegramConnectionService)
	}
	connectionFeatures := publishingconnections.NewFeatureResolver(db, tokenEncryptor, cfg.Zernio)
	features.ConnectionFeatures = connectionFeatures
	analyticsService.ConnectionFeatures = connectionFeatures
	engagementService.ConnectionFeatures = connectionFeatures
	analyticsService.SetFeatureGate(features)
	engagementService.SetFeatureGate(features)

	linkConfig.StopSharedIssuance = cfg.LinkStopIssuance
	var worker *queue.BackgroundWorker
	var laneWorkers inboxWorkers
	var discordPresenceService *discordpresence.Service
	if command.role.runsWorker() {
		for _, app := range providerAppConfigs {
			app = platform.NormalizeAppConfig(app)
			if app.Provider != capabilities.ProviderDiscord || app.ConnectionMode != platform.ConnectionModeBot || app.BotToken == "" || slices.Contains(cfg.DisabledProviders, capabilities.ProviderDiscord) {
				continue
			}
			discordPresenceService, err = discordpresence.NewService(app.BotToken, discordpresence.Options{
				StreamURL: cfg.DiscordPresenceStreamURL,
			})
			if err != nil {
				fatalf("Discord presence configuration is invalid: %v", err)
			}
			break
		}
		workerServices := queue.Services{
			TrackedLinks: linkConfig,
			Publisher:    publishSvc, Tokens: tokenManager, Storage: storage,
			Analytics:      analyticsService,
			YouTubeProfile: youtubeProfileService,
			BotIngress:     botIngressService, Engagement: engagementService, ProviderInbox: inboxIngress,
			Notifications: notificationService, OrganizationOwnership: organizationOwnershipService,
			Video:              videoProcessingService,
			PublicationBuilder: publicationBuilderApplication,
			PlanningRuns:       planningRuns, PostImports: postImportService,
			AccountPreflight: accountPreflightService, ExternalWebhooks: externalWebhookService,
			WorkspaceWebhooks: workspacewebhooks.New(db, tokenEncryptor).WithNotifications(notificationService),
			PostDeletes:       postDeleteService,
		}
		// Each lane claims its registered job kinds one at a time, so scheduled
		// posts and inbox replies never wait behind builds, probes or sweeps.
		newLaneWorker := func(lane jobregistry.Lane) *queue.BackgroundWorker {
			laneWorker := queue.NewWorker(db, newWorkerID(), queue.IdleSafetyPoll, workerServices)
			laneWorker.SetLane(lane)
			return laneWorker
		}
		worker = newLaneWorker(jobregistry.LaneGeneral)
		laneWorkers = inboxWorkers{
			newLaneWorker(jobregistry.LanePublish),
			newLaneWorker(jobregistry.LaneInboxCollection),
			newLaneWorker(jobregistry.LaneInboxSend),
			newLaneWorker(jobregistry.LanePlanning),
			newLaneWorker(jobregistry.LaneMediaVerify),
			newLaneWorker(jobregistry.LaneCommentTriage),
		}
		for _, laneWorker := range append(inboxWorkers{worker}, laneWorkers...) {
			if err := laneWorker.ValidateExecutors(); err != nil {
				fatal(err)
			}
		}
		if err := trackedlinks.Schedule(context.Background(), db); err != nil {
			fatalf("failed to schedule link analytics: %v", err)
		}
		if err := videoProcessingService.EnqueuePendingAnalysis(context.Background()); err != nil {
			fatalf("failed to schedule pending video analysis: %v", err)
		}
		if err := youtubeProfileService.ScheduleSweep(context.Background(), time.Now().UTC()); err != nil {
			fatalf("failed to schedule YouTube profile refresh: %v", err)
		}
		if err := analyticsService.ScheduleSweep(context.Background(), time.Now().UTC()); err != nil {
			fatalf("failed to schedule analytics collection: %v", err)
		}
		if err := engagementService.ScheduleSweep(context.Background(), time.Now().UTC()); err != nil {
			fatalf("failed to schedule engagement collection: %v", err)
		}
		if err := accountPreflightService.Schedule(context.Background(), time.Now().UTC()); err != nil {
			fatalf("failed to schedule upcoming account checks: %v", err)
		}
	}

	defer closeDatabase()
	defer startNotificationListener(cfg.DatabaseURL, string(command.role), db)()
	apiroutes.InstallProblemDetails()
	if command.role.runsWeb() {
		apiGroup := e.Group("/api/v1")
		humaConfig := apiroutes.OpenAPIConfig("1.0.0")
		api := humaecho.NewV4WithGroup(e, apiGroup, humaConfig)
		registerMetaInbox(e, inboxIngress, providerAppConfigs)
		if telegramConnectionService != nil {
			telegramConnectionService.RegisterWebhook(e, botIngressService)
		}

		mediaHandler.RegisterLegacyRoutes(e)
		profileHandler.RegisterLegacyRoutes(e)
		// PostMovo fork: customers buy the plans through Paddle once its keys
		// are set. The entitlement service is the plan service only then.
		sellablePlans, _ := entitlementService.(*postmovoplans.Service)
		planBilling, err := postmovobilling.NewService(sellablePlans, postmovobilling.Config{
			APIKey: cfg.PaddleAPIKey, APIBaseURL: cfg.PaddleAPIBaseURL, Environment: cfg.PaddleEnvironment,
			ClientToken: cfg.PaddleClientToken, WebhookSecret: cfg.PaddleWebhookSecret,
		})
		if err != nil {
			log.Printf("Paid plans are not on sale: %v", err)
		}
		plansHandler := handlers.NewPlansHandler(db, authenticator, entitlementService).WithBilling(planBilling)
		plansHandler.RegisterWebhook(e)
		invitationDeliveryService := workspaceteam.NewService(db, entitlementService, notificationService)
		handlers.NewEmailDeliveryWebhookHandler(invitationDeliveryService, cfg.EmailDeliveryWebhookSecret).RegisterRoutes(e)

		e.GET("/openapi.json", func(c echo.Context) error {
			spec := api.OpenAPI()
			data, err := json.Marshal(spec)
			if err != nil {
				return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to marshal spec"})
			}
			return c.Blob(http.StatusOK, "application/json", data)
		})

		handlers.NewPublicDiscoveryHandler(cfg.PublicURL, cfg.PostmovoMCPURL, version).RegisterRoutes(e)

		mcpHandler := handlers.NewMCPHandler(db, authenticator, entitlementService)
		mcpHandler.SetRateLimiter(ratelimit.NewShared(db), 0, 0)
		mcpHandler.SetToolMode(cfg.MCPMode)
		mcpHandler.SetAdminOnlyFeatures(cfg.EffectiveAdminOnlyFeatures())
		mcpHandler.SetServerVersion(version)
		mcpHandler.SetMediaStorage(storage)
		mcpHandler.SetMediaHandler(mediaHandler)
		mcpHandler.SetPublicMediaVerifier(publicMediaVerifier)
		mcpHandler.SetPublicURL(cfg.PublicURL)
		mcpHandler.SetMCPURL(cfg.PostmovoMCPURL)
		mcpHandler.SetUploadURL(cfg.UploadURL)
		mcpHandler.SetAllowedOrigins(cfg.CORSOrigins)
		mcpHandler.SetProviderCatalog(providers, mastodonAppService != nil)
		mcpHandler.SetProviderReadiness(providerReadinessService)
		mcpHandler.SetTokenEncryptor(tokenEncryptor)
		mcpHandler.SetTokenSource(tokenManager)
		mcpHandler.SetEngagementService(engagementService)
		mcpHandler.SetFeatureGate(features)
		mcpHandler.RegisterRoutes(e)
		mcpOAuthHandler := handlers.NewMCPOAuthHandler(mcpOAuthService, authenticator, cfg.PublicURL)
		mcpOAuthHandler.SetMCPURL(cfg.PostmovoMCPURL)
		mcpOAuthHandler.SetIdentityService(identityService)
		mcpOAuthHandler.SetExternalApplicationService(externalApplicationService)
		mcpOAuthHandler.RegisterEchoRoutes(e)
		apiroutes.RegisterHumaRoutes(api, apiroutes.RouteDeps{
			PublicationPreflight:      publicationpreflight.New(db, decisionGenerator, cfg.EffectiveDecisionModel()),
			AccountFeatures:           features,
			DB:                        db,
			Readiness:                 readiness,
			AuthService:               authService,
			Authenticator:             authenticator,
			SessionService:            sessionService,
			APITokenService:           apiTokenService,
			CLIAuthService:            cliAuthService,
			MCPOAuthService:           mcpOAuthService,
			ExternalApps:              externalApplicationService,
			ExternalWebhooks:          externalWebhookService,
			PlansHandler:              plansHandler,
			BotIngressService:         botIngressService,
			TelegramService:           telegramConnectionService,
			MediaStorage:              storage,
			MediaSigner:               mediaSigner,
			ImageCaptioner:            imageCaptioner,
			MemeProvider:              memeProvider,
			MemeSuggester:             memeSuggester,
			PostBuilder:               postBuilder,
			ContentBuilderEnabled:     publicationBuilderApplication != nil,
			ContentDiscoveryEnabled:   publicationDiscoveryService != nil,
			PublicationBuilder:        publicationBuilderApplication,
			PlanningRuns:              planningRuns,
			PublicationDiscovery:      publicationDiscoveryService,
			Entitlement:               entitlementService,
			TokenEncryptor:            tokenEncryptor,
			TokenSource:               tokenManager,
			MFAService:                mfaService,
			PasswordResetSender:       authMailSender,
			EmailVerificationSender:   authMailSender,
			IdentityEmailSender:       authMailSender,
			EmailVerificationService:  emailVerificationService,
			EmailChangeService:        emailChangeService,
			EmailVerificationRequired: cfg.EmailVerificationRequired,
			AdminOnlyFeatures:         cfg.EffectiveAdminOnlyFeatures(),
			AccountPolicy: handlers.AccountPolicy{
				Required:       cfg.LegalAcceptanceRequired,
				TermsURL:       cfg.TermsURL,
				PrivacyURL:     cfg.PrivacyURL,
				TermsVersion:   cfg.TermsVersion,
				PrivacyVersion: cfg.PrivacyVersion,
				SupportEmail:   cfg.SupportEmail,
			},
			Providers:                    providers,
			ProviderReadinessService:     providerReadinessService,
			ConnectorRegistry:            connectorRegistry,
			ConnectorStore:               connectorStore,
			ProviderRegistrars:           []func(string, platform.Adapter){registerRuntimeProvider},
			MastodonAppService:           mastodonAppService,
			TrackedLinks:                 linkConfig,
			FrontendURL:                  cfg.FrontendURL,
			PublicURL:                    cfg.PublicURL,
			MCPURL:                       cfg.PostmovoMCPURL,
			DisableRegistrations:         cfg.DisableRegistrations,
			DisableLinkedInThreadReplies: cfg.DisableLinkedInThreadReplies,
			StockMediaEnabled:            cfg.StockMediaEnabled,
			PexelsAPIKey:                 cfg.PexelsAPIKey,
			UnsplashAccessKey:            cfg.UnsplashAccessKey,
			PixabayAPIKey:                cfg.PixabayAPIKey,
			IdentityService:              identityService,
			AnalyticsService:             analyticsService,
			PostImportService:            postImportService,
			EngagementService:            engagementService,
			NotificationService:          notificationService,
			OrganizationOwnershipService: organizationOwnershipService,
			AppVersion:                   version,
			AppRevision:                  runningBuildRevision(),
			Edition:                      config.Edition,
			Zernio:                       cfg.Zernio,
			NetworkReview:                cfg.PostmovoNetworkReview,
			GoogleAnalyticsID:            cfg.GoogleAnalyticsID,
			MediaHandler:                 mediaHandler,
			TemplateRenderer:             templateRenderer,
			PublicMediaVerifier:          publicMediaVerifier,
			ProfileHandler:               profileHandler,
			MCPOAuthHandler:              mcpOAuthHandler,
			MCPHandler:                   mcpHandler,
		})
		apiroutes.FinalizeOpenAPIContract(api)

		RegisterSpaRoutes(e, cfg.PublicURL)
	}

	workerCtx, cancelWorker := context.WithCancel(context.Background())
	defer cancelWorker()
	var inboxBackground *inboxProcess
	if worker != nil {
		go worker.Start(workerCtx)
		for _, laneWorker := range laneWorkers {
			go laneWorker.Start(workerCtx)
		}
		inboxBackground = startInboxProcess(workerCtx, append(inboxWorkers{worker}, laneWorkers...), func(ctx context.Context) {
			runInboxMaintenance(ctx, db, inboxIngress)
		})
		if discordPresenceService != nil {
			discordPresenceService.Start(workerCtx)
		}
		log.Printf("Starting PostMovo %s process", command.role)
	}

	var serverErrCh <-chan error
	if command.role.runsWeb() {
		address := listenAddress(cfg.Port)
		log.Println("Starting PostMovo on " + address)
		log.Println("OpenAPI spec available at http://localhost:" + cfg.Port + "/openapi.json")
		serverErrors := make(chan error, 1)
		serverErrCh = serverErrors
		go func() {
			serverErrors <- serveHTTP(e, address)
		}()
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	var runtimeErr error
	select {
	case sig := <-sigCh:
		log.Printf("Shutting down after %s...", sig)
	case err := <-serverErrCh:
		if err != nil && err != http.ErrServerClosed {
			runtimeErr = err
		}
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), processShutdownTimeout)
	defer shutdownCancel()
	var forceWorkerCancellation *time.Timer
	if worker != nil {
		forceWorkerCancellation = time.AfterFunc(processShutdownTimeout-workerCancellationReserve, cancelWorker)
		defer forceWorkerCancellation.Stop()
	}
	var webRuntime webProcess
	if command.role.runsWeb() {
		webRuntime = e
	}
	var workerRuntime workerProcess
	if worker != nil {
		workerRuntime = inboxBackground
	}
	for _, err := range drainRuntime(shutdownCtx, readiness, webRuntime, workerRuntime) {
		log.Printf("Process drain error: %v", err)
	}
	cancelWorker()
	if runtimeErr != nil {
		log.Printf("Server error: %v", runtimeErr)
		return
	}
	log.Printf("PostMovo %s process stopped", command.role)
}

func runCheckConfigCommand(cfg *config.Config) {
	if err := cfg.ValidateRuntime(); err != nil {
		fatal(err)
	}
	if err := cfg.ValidateConfiguredSecrets(); err != nil {
		fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(map[string]string{
		"status":          "ok",
		"edition":         config.Edition,
		"database_driver": databaseDriver,
		"storage_driver":  cfg.StorageDriver,
	}); err != nil {
		fatal(err)
	}
}

// instanceDataDir is the folder that holds media, the bundled PostgreSQL and
// generated secrets: /data in the container image.
func instanceDataDir(mediaPath string) string {
	return filepath.Dir(bundledpg.DataDir(mediaPath))
}

func openApplicationDatabase(cfg *config.Config, command processCommand) (*bun.DB, func()) {
	if cfg.BundledPostgres {
		server, err := bundledpg.Start(context.Background(), bundledpg.DataDir(cfg.MediaPath), log.Printf)
		if err != nil {
			fatal(err)
		}
		bundledPostgres = server
		cfg.DatabaseURL = server.URL()
	} else if strings.TrimSpace(cfg.DatabaseURL) == "" {
		fatal("OPENPOST_DATABASE_URL is not set and no PostgreSQL server programs are installed: set OPENPOST_DATABASE_URL to a PostgreSQL 17 database, or run the official container image, which bundles PostgreSQL")
	}
	db, err := database.Open(cfg.DatabaseURL, string(command.role))
	if err != nil {
		fatal(err)
	}
	closeDatabase := func() {
		if closeErr := db.Close(); closeErr != nil {
			log.Printf("database shutdown failed: %v", closeErr)
		}
		stopBundledPostgres()
	}
	if err := prepareApplicationDatabase(context.Background(), db, cfg, command.role); err != nil {
		closeDatabase()
		fatal(err)
	}
	return db, closeDatabase
}

// prepareApplicationDatabase brings the database to the state role needs:
// secrets resolved and migrations run, or the schema verified for roles that
// do not migrate.
func prepareApplicationDatabase(ctx context.Context, db *bun.DB, cfg *config.Config, role processRole) error {
	// The migrate role needs no secrets.
	needsSecrets := role != processRoleMigrate
	var secrets config.SecretResolution
	if needsSecrets {
		var err error
		if secrets, err = resolveInstanceSecrets(ctx, db, cfg, instanceDataDir(cfg.MediaPath)); err != nil {
			return err
		}
	}
	if err := migrateApplicationDatabase(ctx, db, role); err != nil {
		return err
	}
	if needsSecrets {
		return settleInstanceSecrets(ctx, db, cfg, secrets, instanceDataDir(cfg.MediaPath))
	}
	return nil
}

// migrateApplicationDatabase applies the migrations for roles that migrate;
// other roles only verify the schema.
func migrateApplicationDatabase(ctx context.Context, db *bun.DB, role processRole) error {
	if !role.autoMigrates() {
		return database.RequireCurrentSchema(ctx, db)
	}
	if err := database.Migrate(ctx, db); err != nil {
		return fmt.Errorf("database schema initialization failed: %w", err)
	}
	if err := medialifecycle.AdvanceEditorRevisionMediaBackfill(ctx, db); err != nil {
		return fmt.Errorf("design revision media index failed: %w", err)
	}
	return nil
}

func reportMigrationStatus() {
	if err := json.NewEncoder(os.Stdout).Encode(map[string]string{
		"status":          "migrated",
		"database_driver": databaseDriver,
	}); err != nil {
		fatal(err)
	}
}

func runGrantAdminCommand(db *bun.DB, email string, closeDatabase func()) {
	result, grantErr := grantInstanceAdmin(context.Background(), db, email)
	if grantErr != nil {
		closeDatabase()
		fatal(grantErr)
	}
	if err := json.NewEncoder(os.Stdout).Encode(struct {
		Status string `json:"status"`
		grantAdminResult
	}{Status: "granted", grantAdminResult: result}); err != nil {
		closeDatabase()
		fatal(err)
	}
}

func runCreateAccountCommand(db *bun.DB, jwtSecret string, command *createAccountCommand, closeDatabase func()) {
	result, err := createAccount(context.Background(), db, auth.NewService(jwtSecret), command)
	if err != nil {
		closeDatabase()
		fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(struct {
		Status string `json:"status"`
		accountprovisioning.Result
	}{Status: "created", Result: result}); err != nil {
		closeDatabase()
		fatal(err)
	}
}

func buildTokenEncryptor(cfg *config.Config, closeDatabase func()) *crypto.TokenEncryptor {
	if cfg.EncryptionKeyID == "" {
		return crypto.NewTokenEncryptor(cfg.EncryptionKey)
	}
	tokenEncryptor, err := crypto.NewTokenEncryptorWithKeyring(
		cfg.EncryptionKeyID,
		cfg.EncryptionKey,
		cfg.EncryptionPreviousKeys,
	)
	if err != nil {
		closeDatabase()
		fatalf("invalid encryption keyring configuration: %v", err)
	}
	return tokenEncryptor
}

func runKeyRotationCommand(db *bun.DB, tokenEncryptor *crypto.TokenEncryptor, closeDatabase func()) {
	rotationCtx, cancelRotation := context.WithTimeout(context.Background(), encryptionRotationTimeout)
	result, rotationErr := encryptionrotation.Rotate(rotationCtx, db, tokenEncryptor)
	cancelRotation()
	if rotationErr != nil {
		closeDatabase()
		fatalf("encryption key rotation failed: %v", rotationErr)
	}
	if err := json.NewEncoder(os.Stdout).Encode(struct {
		Status string `json:"status"`
		encryptionrotation.Result
	}{Status: "rotated", Result: result}); err != nil {
		closeDatabase()
		fatal(err)
	}
}

func fatal(values ...any) {
	log.Print(values...)
	stopBundledPostgres()
	os.Exit(1)
}

func fatalf(format string, values ...any) {
	log.Printf(format, values...)
	stopBundledPostgres()
	os.Exit(1)
}

// bundledPostgres is the PostgreSQL child process when the image runs its
// own database; every exit path stops it.
var bundledPostgres *bundledpg.Server

func stopBundledPostgres() {
	if bundledPostgres != nil {
		bundledPostgres.Stop()
	}
}

func runningBuildRevision() string {
	if strings.TrimSpace(commit) != "" && commit != "unknown" {
		return commit
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	revision := ""
	dirty := false
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.modified":
			dirty = setting.Value == "true"
		}
	}
	if revision == "" {
		return "unknown"
	}
	if dirty {
		return revision + "-dirty"
	}
	return revision
}

// Bluesky has no instance table like Mastodon's, so the connected accounts are
// the record of which PDSes need an adapter after a restart.
func fediverseInstanceRegistryEntries(ctx context.Context, db *bun.DB, providers map[string]platform.Adapter) ([]platform.RegistryEntry, error) {
	// Credential-connected Fediverse instances (PeerTube, Lemmy, PieFed)
	// need no stored OAuth client: the adapter is stateless besides the
	// instance URL, so distinct connected instances re-register here at
	// startup exactly like Bluesky PDS entries.
	constructors := map[string]func(string) platform.Adapter{
		capabilities.ProviderPeerTube:  func(instanceURL string) platform.Adapter { return platform.NewPeerTubeAdapter(instanceURL) },
		capabilities.ProviderLemmy:     func(instanceURL string) platform.Adapter { return platform.NewLemmyAdapter(instanceURL) },
		capabilities.ProviderPieFed:    func(instanceURL string) platform.Adapter { return platform.NewPieFedAdapter(instanceURL) },
		capabilities.ProviderWordPress: func(instanceURL string) platform.Adapter { return platform.NewWordPressAdapter(instanceURL) },
		capabilities.ProviderListmonk:  func(instanceURL string) platform.Adapter { return platform.NewListmonkAdapter(instanceURL) },
	}
	entries := make([]platform.RegistryEntry, 0)
	seen := map[string]struct{}{}
	for provider, construct := range constructors {
		if _, ok := providers[provider]; !ok {
			continue
		}
		var instanceURLs []string
		if err := db.NewSelect().
			ColumnExpr("DISTINCT instance_url").
			TableExpr("social_accounts").
			Where("platform = ?", provider).
			Where("is_active = ?", true).
			Where("instance_url IS NOT NULL AND instance_url <> ?", "").
			Scan(ctx, &instanceURLs); err != nil {
			return nil, err
		}
		for _, instanceURL := range instanceURLs {
			key := platform.AccountProviderKey(provider, instanceURL, "")
			if _, exists := providers[key]; exists {
				continue
			}
			if _, duplicate := seen[key]; duplicate {
				continue
			}
			seen[key] = struct{}{}
			entries = append(entries, platform.RegistryEntry{
				Key:         key,
				Provider:    provider,
				Name:        instanceURL,
				InstanceURL: instanceURL,
				Adapter:     construct(instanceURL),
			})
		}
	}
	return entries, nil
}

func blueskyPDSRegistryEntries(ctx context.Context, db *bun.DB, providers map[string]platform.Adapter) ([]platform.RegistryEntry, error) {
	if _, ok := providers[capabilities.ProviderBluesky]; !ok {
		return nil, nil
	}
	var instanceURLs []string
	if err := db.NewSelect().
		ColumnExpr("DISTINCT instance_url").
		TableExpr("social_accounts").
		Where("platform = ?", capabilities.ProviderBluesky).
		Where("is_active = ?", true).
		Where("instance_url IS NOT NULL AND instance_url <> ?", "").
		Scan(ctx, &instanceURLs); err != nil {
		return nil, err
	}
	entries := make([]platform.RegistryEntry, 0, len(instanceURLs))
	seen := map[string]struct{}{}
	for _, instanceURL := range instanceURLs {
		key := platform.AccountProviderKey(capabilities.ProviderBluesky, instanceURL, "")
		if _, exists := providers[key]; exists {
			continue
		}
		if _, duplicate := seen[key]; duplicate {
			continue
		}
		seen[key] = struct{}{}
		entries = append(entries, platform.RegistryEntry{
			Key:         key,
			Provider:    capabilities.ProviderBluesky,
			Name:        instanceURL,
			InstanceURL: instanceURL,
			Adapter:     platform.NewResolvedBlueskyAdapter(instanceURL),
		})
	}
	return entries, nil
}

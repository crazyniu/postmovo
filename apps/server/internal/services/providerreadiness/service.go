package providerreadiness

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
)

type ServiceOptions struct {
	ZernioKeyFingerprint         string
	Now                          func() time.Time
	DisabledProviders            []string
	DynamicRegistrationProviders []string
	DefaultControl               RuntimeControlState
	Configurations               *ConfigurationCatalog
	ManagedProduction            bool
	EnforceCertification         bool
	CurrentRevision              string
}

type Service struct {
	zernioKeyFingerprint string
	ledger               Ledger
	authorizations       AuthorizationSource
	now                  func() time.Time
	disabledProviders    map[string]struct{}
	implemented          map[string]struct{}
	dynamicRegistration  map[string]struct{}
	defaultControl       RuntimeControlState
	configurations       *ConfigurationCatalog
	enforceCertification bool
	currentRevision      string
	deployment           DeploymentEnvironment
	providerEnv          ProviderEnvironment
	cache                *readCache
}

func NewService(ledger Ledger, options ServiceOptions) *Service {
	now := options.Now
	if now == nil {
		now = time.Now
	}
	disabled := make(map[string]struct{}, len(options.DisabledProviders))
	for _, provider := range options.DisabledProviders {
		if providerPattern.MatchString(provider) {
			disabled[provider] = struct{}{}
		}
	}
	implemented := make(map[string]struct{})
	for _, capability := range capabilities.All() {
		implemented[capability.Provider] = struct{}{}
	}
	dynamicRegistration := make(map[string]struct{}, len(options.DynamicRegistrationProviders))
	for _, provider := range options.DynamicRegistrationProviders {
		provider = strings.ToLower(strings.TrimSpace(provider))
		if _, ok := implemented[provider]; ok {
			dynamicRegistration[provider] = struct{}{}
		}
	}
	defaultControl := options.DefaultControl
	if defaultControl != RuntimeControlStateEnabled {
		defaultControl = RuntimeControlStateUnknown
	}
	deployment := DeploymentEnvironmentLocal
	providerEnv := ProviderEnvironmentDevelopment
	if options.ManagedProduction {
		deployment = DeploymentEnvironmentProduction
		providerEnv = ProviderEnvironmentProduction
	}
	service := &Service{
		zernioKeyFingerprint: options.ZernioKeyFingerprint,
		ledger:               ledger,
		now:                  now,
		disabledProviders:    disabled,
		implemented:          implemented,
		dynamicRegistration:  dynamicRegistration,
		defaultControl:       defaultControl,
		configurations:       options.Configurations,
		enforceCertification: options.EnforceCertification,
		currentRevision:      strings.TrimSpace(options.CurrentRevision),
		deployment:           deployment,
		providerEnv:          providerEnv,
	}
	service.authorizations, _ = ledger.(AuthorizationSource)
	return service
}

// WithLedger returns a request-scoped copy that reads authorization and
// readiness facts through the supplied database boundary. Scheduling uses it
// with the same transaction that locks and snapshots the publication.
func (s *Service) WithLedger(ledger Ledger) *Service {
	if s == nil {
		return nil
	}
	clone := *s
	clone.ledger = ledger
	clone.authorizations, _ = ledger.(AuthorizationSource)
	// Facts read through another ledger boundary must never be reused.
	clone.cache = nil
	return &clone
}

type PublicationDecisionInput struct {
	Provider                    string
	InstanceURL                 string
	AccountKind                 string
	CurrentAccountReferenceHash string
	Capability                  capabilities.Capability
	Operation                   Operation
	Intent                      ExecutionIntent
	PolicyMode                  string
	Authorization               AuthorizationEvidence
}

func (s *Service) DecideConnection(ctx context.Context, provider, instanceURL string, intent ExecutionIntent) Decision {
	configuration := s.resolveConnectionConfiguration(provider, instanceURL)
	contract, _ := ConnectionContract(provider, s != nil && s.enforceCertification)
	return s.Decide(ctx, DecisionRequest{
		Implemented:     s.isImplemented(provider),
		Subject:         s.subject(configuration, "", "", OperationConnect, "default"),
		Intent:          intent,
		CurrentRevision: s.revision(),
		Contract:        contract,
		Configuration:   configuration.Evidence,
		Authorization:   AuthorizationEvidence{State: AuthorizationStateNotApplicable},
		Policy:          PolicyEvidence{State: PolicyStateAllowed},
	})
}

func (s *Service) DecidePublication(ctx context.Context, input PublicationDecisionInput) Decision {
	return s.decidePublication(ctx, input, nil)
}

// DecideAccountPublication resolves the account's authorization and applies
// the same projection used by scheduling, workers, REST, MCP, and CLI views.
func (s *Service) DecideAccountPublication(
	ctx context.Context,
	account models.SocialAccount,
	capability capabilities.Capability,
	operation Operation,
	intent ExecutionIntent,
	policyMode string,
) Decision {
	accountReferenceHash, referenceErr := AccountReferenceHash(account)
	if s == nil || s.authorizations == nil {
		return s.decidePublication(ctx, PublicationDecisionInput{
			Provider: account.Platform, InstanceURL: accountConfigurationRef(account),
			AccountKind: AccountKind(account), Capability: capability,
			Operation: operation, Intent: intent, PolicyMode: policyMode,
			CurrentAccountReferenceHash: accountReferenceHash,
		}, errors.Join(errors.New("provider authorization source is unavailable"), referenceErr))
	}
	authorization, err := s.authorizationForAccount(ctx, account, s.decisionTime())
	err = errors.Join(err, referenceErr)
	if account.PublishingConnectionID != "" {
		// Use the backend binding and runtime controls independently of native OAuth.
		if authorization.serverKeyFingerprint != "" && authorization.serverKeyFingerprint != s.zernioKeyFingerprint {
			authorization = AuthorizationEvidence{State: AuthorizationStateReconnectRequired}
		}
		feed, supported := capabilities.ZernioCapability(account.Platform, capability.Profile, capability.OutputProfile)
		if err != nil || intent != ExecutionIntentProduction ||
			account.PublishingBackend != models.PublishingBackendZernio || !supported || account.Platform != capability.Provider {
			return UnavailableDecision(operation)
		}
		fingerprint, _ := digestJSON([]string{account.PublishingBackend, "v2", account.PublishingConnectionID})
		config := RuntimeConfiguration{Provider: account.Platform, ProviderEnvironment: s.providerEnv, AppFingerprint: fingerprint}
		mode := account.Platform + ".zernio"
		contract, err := PublicationContract(feed, operation, s.enforceCertification, account.PublishingBackend, mode)
		if err != nil {
			return UnavailableDecision(operation)
		}
		return s.Decide(ctx, DecisionRequest{
			Implemented: true, Subject: s.subject(config, account.PublishingBackend, feed.OutputProfile, operation, mode),
			CurrentAccountReferenceHash: accountReferenceHash, Intent: intent, CurrentRevision: s.revision(), Contract: contract,
			Configuration: ConfigurationEvidence{State: ConfigurationStateConfigured, Source: ConfigurationSourceDatabase, AppFingerprint: fingerprint},
			Authorization: authorization, Policy: PolicyEvidence{State: PolicyStateAllowed},
		})
	}
	return s.decidePublication(ctx, PublicationDecisionInput{
		Provider: account.Platform, InstanceURL: accountConfigurationRef(account),
		AccountKind: AccountKind(account), Capability: capability,
		Operation: operation, Intent: intent, PolicyMode: policyMode,
		CurrentAccountReferenceHash: accountReferenceHash, Authorization: authorization,
	}, err)
}

// DecideAccountOperation evaluates discovery, observation, and analytics
// independently from connection and publishing.
func (s *Service) DecideAccountOperation(ctx context.Context, account models.SocialAccount, operation Operation, intent ExecutionIntent) Decision {
	if account.PublishingConnectionID != "" {
		return UnavailableDecision(operation)
	}
	configuration := s.resolveConfiguration(account.Platform, accountConfigurationRef(account))
	accountKind := AccountKind(account)
	policyMode := account.Platform + "." + string(operation)
	contract, _ := s.certificationContract(account.Platform, capabilities.Capability{}, operation, accountKind, policyMode)
	accountReferenceHash, referenceErr := AccountReferenceHash(account)
	request := DecisionRequest{
		Implemented:                 s.isAccountOperationImplemented(account, operation),
		Subject:                     s.subject(configuration, accountKind, "", operation, policyMode),
		CurrentAccountReferenceHash: accountReferenceHash,
		Intent:                      intent,
		CurrentRevision:             s.revision(),
		Contract:                    contract,
		Configuration:               configuration.Evidence,
		Authorization:               AuthorizationEvidence{State: AuthorizationStateNotApplicable},
		Policy:                      PolicyEvidence{State: PolicyStateAllowed},
	}
	if referenceErr != nil {
		return unavailableDecision(request, s.currentTime())
	}
	if contract.Requirements.RequireAuthorization {
		if s == nil || s.authorizations == nil {
			return unavailableDecision(request, s.currentTime())
		}
		authorization, err := s.authorizationForAccount(ctx, account, s.decisionTime())
		if err != nil {
			return unavailableDecision(request, s.currentTime())
		}
		request.Authorization = authorization
	}
	return s.Decide(ctx, request)
}

func accountConfigurationRef(account models.SocialAccount) string {
	if account.Platform == capabilities.ProviderInstagram &&
		platform.AccountProviderKey(account.Platform, account.InstanceURL, account.CapabilityState) == capabilities.ProviderInstagram+":"+platform.ConnectionModeInstagramLogin {
		return platform.ConnectionModeInstagramLogin
	}
	if account.Platform == capabilities.ProviderDiscord &&
		platform.AccountProviderKey(account.Platform, account.InstanceURL, account.CapabilityState) == capabilities.ProviderDiscord+":"+platform.ConnectionModeBot {
		return platform.ConnectionModeBot
	}
	return account.InstanceURL
}

func (s *Service) decidePublication(ctx context.Context, input PublicationDecisionInput, authorizationErr error) Decision {
	configuration := s.resolveConfiguration(input.Provider, input.InstanceURL)
	outputProfile := strings.TrimSpace(input.Capability.OutputProfile)
	if outputProfile == "" {
		outputProfile = strings.TrimSpace(input.Capability.Profile)
	}
	accountKind := strings.TrimSpace(input.AccountKind)
	if accountKind == "" {
		accountKind = "standard"
	}
	policyMode := normalizedPolicyToken(input.PolicyMode, input.Provider+".unspecified")
	contract, _ := s.certificationContract(input.Provider, input.Capability, input.Operation, accountKind, policyMode)
	request := DecisionRequest{
		Implemented:                 s.isPublicationImplemented(input.Provider, outputProfile),
		Subject:                     s.subject(configuration, accountKind, outputProfile, input.Operation, policyMode),
		CurrentAccountReferenceHash: input.CurrentAccountReferenceHash,
		Intent:                      input.Intent,
		CurrentRevision:             s.revision(),
		Contract:                    contract,
		Configuration:               configuration.Evidence,
		Authorization:               input.Authorization,
		Policy:                      PolicyEvidence{State: PolicyStateAllowed},
	}
	if authorizationErr != nil {
		return unavailableDecision(request, s.currentTime())
	}
	return s.Decide(ctx, request)
}

// RegisterRuntimeApp adds a dynamically discovered provider application to the
// same catalog used by all readiness decisions.
func (s *Service) RegisterRuntimeApp(app RuntimeApp) error {
	if s == nil || s.configurations == nil {
		return errors.New("provider configuration catalog is unavailable")
	}
	return s.configurations.Register(app)
}

func (s *Service) ProviderEnvironment() ProviderEnvironment {
	if s == nil {
		return ProviderEnvironmentUnknown
	}
	return s.providerEnv
}

func (s *Service) Configuration(provider, instanceURL string) RuntimeConfiguration {
	return s.resolveConfiguration(provider, instanceURL)
}

func (s *Service) resolveConfiguration(provider, instanceURL string) RuntimeConfiguration {
	providerEnv := ProviderEnvironmentDevelopment
	if s != nil {
		providerEnv = s.providerEnv
	}
	if s == nil || s.configurations == nil {
		return (*ConfigurationCatalog)(nil).Resolve(provider, instanceURL, providerEnv)
	}
	return s.configurations.Resolve(provider, instanceURL, providerEnv)
}

// resolveConnectionConfiguration is the single configuration rule behind every
// connect gate and the provider-readiness projection. For a provider with
// dynamic registration, connecting any instance is governed by the
// provider-wide dynamic decision unless an operator or administrator
// configured an app for that exact instance. An instance this process has not
// registered yet (typed differently, or registered by another replica) is
// therefore never reported as missing configuration (#514, #575).
func (s *Service) resolveConnectionConfiguration(provider, instanceURL string) RuntimeConfiguration {
	configuration := s.resolveConfiguration(provider, instanceURL)
	provider = strings.ToLower(strings.TrimSpace(provider))
	if s == nil {
		return configuration
	}
	if _, ok := s.dynamicRegistration[provider]; !ok {
		return configuration
	}
	if configuration.Evidence.State != ConfigurationStateMissing &&
		configuration.Evidence.Source != ConfigurationSourceDynamic {
		return configuration
	}
	fingerprint, _ := digestJSON(struct {
		Provider string `json:"provider"`
		Mode     string `json:"mode"`
	}{Provider: provider, Mode: "dynamic_registration"})
	return RuntimeConfiguration{
		Provider:            provider,
		AppFingerprint:      fingerprint,
		ProviderEnvironment: s.providerEnv,
		Evidence: ConfigurationEvidence{
			State: ConfigurationStateDynamic, Source: ConfigurationSourceDynamic,
			AppFingerprint: fingerprint,
		},
	}
}

func (s *Service) certificationContract(
	provider string,
	capability capabilities.Capability,
	operation Operation,
	accountKind string,
	policyMode string,
) (CertificationContract, error) {
	// Only publishing keeps the explicit evidence gate; account reads, such as
	// Discord bot analytics, never need recorded proof.
	if operation.IsPublish() {
		return PublicationContract(capability, operation, s != nil && s.enforceCertification, accountKind, policyMode)
	}
	return OperationContract(provider, operation, false, accountKind)
}

func (s *Service) isImplemented(provider string) bool {
	if s == nil {
		return false
	}
	_, ok := s.implemented[strings.ToLower(strings.TrimSpace(provider))]
	return ok
}

func (s *Service) isAccountOperationImplemented(account models.SocialAccount, operation Operation) bool {
	return s.isImplemented(account.Platform) && AccountOperationApplies(account, operation)
}

func (s *Service) isPublicationImplemented(provider, outputProfile string) bool {
	if !s.isImplemented(provider) || strings.TrimSpace(outputProfile) == "" {
		return false
	}
	capability, ok := capabilities.FindOutput(provider, outputProfile)
	return ok && capability.Provider == provider
}

func (s *Service) subject(
	configuration RuntimeConfiguration,
	accountKind, outputProfile string,
	operation Operation,
	policyMode string,
) Subject {
	deployment := DeploymentEnvironmentLocal
	if s != nil {
		deployment = s.deployment
	}
	return Subject{
		Provider:              configuration.Provider,
		AppFingerprint:        configuration.AppFingerprint,
		DeploymentEnvironment: deployment,
		ProviderEnvironment:   configuration.ProviderEnvironment,
		InstanceFingerprint:   configuration.InstanceFingerprint,
		AccountKind:           accountKind,
		OutputProfile:         outputProfile,
		Operation:             operation,
		PolicyMode:            policyMode,
	}
}

func (s *Service) revision() string {
	if s == nil {
		return "unknown"
	}
	return s.currentRevision
}

// Decide resolves approval, local/live certification, and runtime controls from
// one repository before calling the pure projection. Repository failures become
// an explicit blocked decision; callers never need to choose between an error
// path and a safe result.
func (s *Service) Decide(ctx context.Context, request DecisionRequest) Decision {
	now := s.decisionTime()
	if s == nil || s.ledger == nil {
		return unavailableDecision(request, now)
	}
	if _, disabled := s.disabledProviders[request.Subject.Provider]; disabled {
		return Evaluate(evaluationInput(request, now, ApprovalEvidence{
			State: ApprovalStateUnknown,
		}, RuntimeControl{
			State:      RuntimeControlStateDisabled,
			ReasonCode: "environment_disabled",
		}, nil, nil))
	}
	approval, err := s.approvalFor(ctx, request.Subject)
	if err != nil && !errors.Is(err, ErrLedgerFactNotFound) {
		return unavailableDecision(request, now)
	}
	approvalEvidence := ApprovalEvidence{State: ApprovalStateUnknown}
	if approval != nil {
		approvalEvidence = approval.Evidence
	}

	control, err := s.controlFor(ctx, request.Subject, now)
	if err != nil {
		if !errors.Is(err, ErrLedgerFactNotFound) {
			return unavailableDecision(request, now)
		}
		control = RuntimeControl{State: s.defaultControl}
	}

	var local *CertificationEvidence
	if request.Contract.Requirements.RequireLocalEvidence {
		local, err = s.certificationFor(ctx, request.Subject, EvidenceKindLocal, "")
		if err != nil && !errors.Is(err, ErrLedgerFactNotFound) {
			return unavailableDecision(request, now)
		}
	}
	var live *CertificationEvidence
	if request.Contract.Requirements.RequireLiveEvidence {
		live, err = s.certificationFor(
			ctx, request.Subject, EvidenceKindLive, request.CurrentAccountReferenceHash,
		)
		if err != nil && !errors.Is(err, ErrLedgerFactNotFound) {
			return unavailableDecision(request, now)
		}
	}

	return Evaluate(evaluationInput(request, now, approvalEvidence, control, local, live))
}

func (s *Service) Require(ctx context.Context, request DecisionRequest) (Decision, error) {
	decision := s.Decide(ctx, request)
	if decision.Executable {
		return decision, nil
	}
	return decision, &NotReadyError{Decision: decision}
}

type NotReadyError struct {
	Decision Decision
}

func (e *NotReadyError) Error() string {
	if e == nil {
		return "provider operation is not ready"
	}
	return fmt.Sprintf("provider operation is not ready: %s", e.Decision.State)
}

func evaluationInput(
	request DecisionRequest,
	now time.Time,
	approval ApprovalEvidence,
	control RuntimeControl,
	local, live *CertificationEvidence,
) EvaluationInput {
	return EvaluationInput{
		Now:                         now,
		Implemented:                 request.Implemented,
		Subject:                     request.Subject,
		CurrentAccountReferenceHash: request.CurrentAccountReferenceHash,
		Intent:                      request.Intent,
		CurrentRevision:             request.CurrentRevision,
		Contract:                    request.Contract,
		Configuration:               request.Configuration,
		Approval:                    approval,
		Authorization:               request.Authorization,
		Policy:                      request.Policy,
		Control:                     control,
		LocalEvidence:               local,
		LiveEvidence:                live,
	}
}

func unavailableDecision(request DecisionRequest, now time.Time) Decision {
	contractDigest, _ := request.Contract.Digest()
	return Decision{
		State:          EffectiveStateDegraded,
		ContractDigest: contractDigest,
		Facts: Facts{
			Configuration:     effectiveConfigurationState(request.Configuration),
			LocalTest:         EvidenceStateMissing,
			LiveCertification: EvidenceStateMissing,
			Approval:          ApprovalStateUnknown,
			Authorization:     effectiveAuthorizationState(request.Authorization, now),
			Control:           RuntimeControlStateUnknown,
			Policy:            effectivePolicyState(request.Policy),
		},
		Blockers: []Blocker{{Code: BlockerReadinessUnavailable}},
	}
}

// UnavailableDecision is the only safe projection when a production entry
// point has not been wired to the readiness service. It keeps constructors and
// tests from turning dependency injection into an authorization bypass.
func UnavailableDecision(Operation) Decision {
	decision := Decision{
		State: EffectiveStateDegraded,
		Facts: Facts{
			Configuration: ConfigurationStateUnknown, LocalTest: EvidenceStateMissing,
			LiveCertification: EvidenceStateMissing, Approval: ApprovalStateUnknown,
			Authorization: AuthorizationStateUnknown, Control: RuntimeControlStateUnknown,
			Policy: PolicyStateUnknown,
		},
		Blockers: []Blocker{{Code: BlockerReadinessUnavailable}},
	}
	decision.Connectable = false
	decision.Publishable = false
	return decision
}

func (s *Service) currentTime() time.Time {
	if s == nil || s.now == nil {
		return time.Now().UTC()
	}
	return s.now().UTC()
}

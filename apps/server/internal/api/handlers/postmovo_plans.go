package handlers

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/services/entitlements"
	"github.com/openpost/backend/internal/services/postmovobilling"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/services/postmovostores"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// PostMovo's plans: Essentials, Team and Agency, each for a number of channels,
// and a free trial an organization has once. The plan belongs to the
// organization; every workspace in it reads the same one. Plans are bought in
// postmovo_plan_checkout.go; an instance admin can also set one.

// PlansHandler serves the organization's plan. Without a plan service the
// instance has no plans and reports so.
type PlansHandler struct {
	db    *bun.DB
	auth  middleware.Authenticator
	plans *postmovoplans.Service
	// billing sells the plans. It is nothing until Paddle is set up.
	billing *postmovobilling.Service
	// stores checks what was bought in the phone app.
	stores *postmovostores.Service
}

// NewPlansHandler takes the instance's entitlement service: plans are on when
// it is PostMovo's plan service.
func NewPlansHandler(db *bun.DB, auth middleware.Authenticator, entitlement entitlements.Service) *PlansHandler {
	plans, _ := entitlement.(*postmovoplans.Service)
	return &PlansHandler{db: db, auth: auth, plans: plans}
}

// WithBilling lets customers buy the plans.
func (h *PlansHandler) WithBilling(billing *postmovobilling.Service) *PlansHandler {
	h.billing = billing
	return h
}

// WithPhoneStores lets customers buy the plans in the phone app.
func (h *PlansHandler) WithPhoneStores(stores *postmovostores.Service) *PlansHandler {
	h.stores = stores
	return h
}

type PlanSubscription struct {
	Store    string     `json:"store" enum:"paddle,app_store,google_play" doc:"Who collects for the plan. A plan bought in the phone app is changed and canceled in that phone's store."`
	Status   string     `json:"status" doc:"The subscription's status, such as active or past_due"`
	RenewsAt *time.Time `json:"renews_at,omitempty" doc:"When the next payment is due"`
	EndsAt   *time.Time `json:"ends_at,omitempty" doc:"When a canceled subscription ends"`
}

type PlanTrial struct {
	Available bool       `json:"available" doc:"The organization can start its free trial: with the first plan it buys, or without one where plans are not on sale yet"`
	Active    bool       `json:"active" doc:"A trial is running. With a subscription, the plan is charged when it ends."`
	EndsAt    *time.Time `json:"ends_at,omitempty"`
	Days      int        `json:"days" doc:"How long the trial runs"`
	// UsedChannel explains a missing offer.
	UsedChannel string `json:"used_channel,omitempty" doc:"A connected channel that already had a free trial in another organization, which is why there is none here"`
}

type PlanLimits struct {
	Channels                 *int64 `json:"channels,omitempty" doc:"Connected channels. Absent when unlimited."`
	ScheduledPostsPerChannel *int64 `json:"scheduled_posts_per_channel,omitempty" doc:"Absent when unlimited"`
	ScheduledThreads         *int64 `json:"scheduled_threads,omitempty" doc:"Absent when unlimited"`
	Users                    *int64 `json:"users,omitempty" doc:"Absent when unlimited"`
	Workspaces               *int64 `json:"workspaces,omitempty" doc:"Absent when unlimited"`
	Ideas                    *int64 `json:"ideas,omitempty" doc:"Ideas the organization keeps. Absent when unlimited."`
	StorageBytes             *int64 `json:"storage_bytes,omitempty" doc:"Media the organization keeps. Absent when unlimited."`
	X                        bool   `json:"x" doc:"Whether the plan connects X channels"`
	APIKeys                  *int64 `json:"api_keys,omitempty" doc:"API keys a person keeps. Absent when unlimited."`
	AppClients               *int64 `json:"app_clients,omitempty" doc:"App clients a person keeps. Absent when unlimited."`
}

type PlanBody struct {
	Enabled           bool        `json:"enabled" doc:"False when this instance has no plans or limits"`
	Plan              string      `json:"plan" enum:"none,free,essentials,team,agency" doc:"The plan in effect. With none, nothing is published until the organization picks a plan."`
	PlanAfter         string      `json:"plan_after,omitempty" enum:"none,free" doc:"The plan once this one ends and no other is paid for. Absent when this instance has no plans."`
	PaidChannels      int         `json:"paid_channels" doc:"Channels a plan with a price connects; 0 without one"`
	BillingCycle      string      `json:"billing_cycle" enum:"monthly,yearly"`
	Trial             PlanTrial   `json:"trial"`
	Limits            PlanLimits  `json:"limits"`
	XPosts            *PlanXPosts `json:"x_posts,omitempty" doc:"Posts on X, across the organization. Absent on a plan without them."`
	XLinksAdded       bool        `json:"x_links_added,omitempty" doc:"Only in the answer to a payment: the posts with a link it bought are there"`
	ConnectedChannels int         `json:"connected_channels" doc:"Channels connected across the organization"`
	LockedAccountIDs  []string    `json:"locked_account_ids" doc:"Channels the plan locks: nothing publishes to them until the plan covers them"`
	CanManage         bool        `json:"can_manage" doc:"Whether the caller may change the plan"`
	CheckoutAvailable bool        `json:"checkout_available" doc:"Whether paid plans can be bought here"`
	Members           int         `json:"members" doc:"People in the organization"`
	BillingEmail      string      `json:"billing_email,omitempty" doc:"Where invoices go; the organization owner's address until one is set. Only for callers who can manage the plan."`

	Subscription *PlanSubscription `json:"subscription,omitempty" doc:"The subscription that pays for the plan, also during its free trial. Absent without one and on a plan set by an instance admin."`

	// PhoneStores is for the phone app only. Its type is open so that nothing of
	// it reaches the public API description.
	PhoneStores any `json:"phone_stores,omitempty" hidden:"true"`
}

type PlanOutput struct {
	Body PlanBody
}

type WorkspacePlanInput struct {
	ID string `path:"id" doc:"Workspace ID"`
}

type SetBillingEmailInput struct {
	ID   string `path:"id" doc:"Workspace ID"`
	Body struct {
		Email string `json:"email" maxLength:"254" doc:"Where invoices go. Empty goes back to the organization owner's address."`
	}
}

type SetWorkspacePlanInput struct {
	ID   string `path:"id" doc:"Workspace ID"`
	Body struct {
		Plan         string `json:"plan" enum:"free,essentials,team,agency"`
		Channels     int    `json:"channels,omitempty" minimum:"0" maximum:"1000" doc:"Channels to grant beside the plan's own; the larger number counts"`
		BillingCycle string `json:"billing_cycle,omitempty" enum:"monthly,yearly"`
		ResetTrial   bool   `json:"reset_trial,omitempty" doc:"Let the organization claim the trial again, ending one that is running"`
	}
}

func (h *PlansHandler) RegisterRoutes(api huma.API) {
	h.registerCheckoutRoutes(api)
	h.registerStoreRoutes(api)
	h.registerChannelRoutes(api)
	huma.Register(api, huma.Operation{
		OperationID: "get-workspace-plan", Method: http.MethodGet, Path: "/workspaces/{id}/plan",
		Summary:     "Get the organization's plan",
		Description: "The plan, trial, limits and locked channels of the workspace's organization.",
		Tags:        []string{tagWorkspaces},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{403, 404},
	}, h.get)
	huma.Register(api, huma.Operation{
		OperationID: "claim-plan-trial", Method: http.MethodPost, Path: "/workspaces/{id}/plan/trial",
		Summary:     "Start the Team trial without a card",
		Description: "Starts the organization's free trial where plans are not on sale yet. It runs once, on the Free plan, and needs workspace admin access. Once plans are on sale, the trial starts with the checkout.",
		Tags:        []string{tagWorkspaces},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{403, 404, 409},
	}, h.claimTrial)
	huma.Register(api, huma.Operation{
		OperationID: "set-workspace-plan", Method: http.MethodPut, Path: "/workspaces/{id}/plan",
		Summary:     "Set the organization's paid plan",
		Description: "Instance admins only: gives the organization a plan and, when it needs more, a larger number of channels, and can reset the trial.",
		Tags:        []string{tagWorkspaces},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 403, 404},
	}, h.set)
	huma.Register(api, huma.Operation{
		OperationID: "set-plan-billing-email", Method: http.MethodPut, Path: "/workspaces/{id}/plan/billing-email",
		Summary:     "Set where invoices go",
		Description: "Stores the organization's billing email. Needs workspace admin access.",
		Tags:        []string{tagWorkspaces},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 403, 404, 409},
	}, h.setBillingEmail)
}

func (h *PlansHandler) setBillingEmail(ctx context.Context, input *SetBillingEmailInput) (*PlanOutput, error) {
	userID := middleware.GetUserID(ctx)
	if err := requireWorkspaceLevel(ctx, h.db, input.ID, userID, workspaceaccess.LevelAdminister); err != nil {
		return nil, err
	}
	if h.plans == nil {
		return nil, huma.Error409Conflict("this instance has no plans")
	}
	email := strings.TrimSpace(input.Body.Email)
	if email != "" {
		if address, err := mail.ParseAddress(email); err != nil || address.Address != email {
			return nil, huma.Error400BadRequest("Enter a valid email address.")
		}
	}
	organizationID, err := h.plans.OrganizationOfWorkspace(ctx, input.ID)
	if err != nil {
		return nil, planLoadError(err)
	}
	if h.billing != nil {
		contact, err := h.plans.Contact(ctx, organizationID, email)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load the billing email")
		}
		if err := h.billing.SetEmail(ctx, organizationID, contact.Email); err != nil {
			return nil, planBillingError(ctx, err)
		}
	}
	if err := h.plans.SetBillingEmail(ctx, organizationID, email); err != nil {
		return nil, huma.Error500InternalServerError("failed to save the billing email")
	}
	standing, err := h.plans.Standing(ctx, organizationID)
	if err != nil {
		return nil, planLoadError(err)
	}
	return h.output(ctx, input.ID, userID, standing)
}

func (h *PlansHandler) get(ctx context.Context, input *WorkspacePlanInput) (*PlanOutput, error) {
	userID := middleware.GetUserID(ctx)
	if err := requireWorkspaceLevel(ctx, h.db, input.ID, userID, workspaceaccess.LevelRead); err != nil {
		return nil, err
	}
	if h.plans == nil {
		return &PlanOutput{Body: PlanBody{Plan: string(postmovoplans.Team), BillingCycle: "monthly", Limits: PlanLimits{X: true}, LockedAccountIDs: []string{}}}, nil
	}
	standing, err := h.plans.StandingOfWorkspace(ctx, input.ID)
	if err != nil {
		return nil, planLoadError(err)
	}
	return h.output(ctx, input.ID, userID, standing)
}

func (h *PlansHandler) claimTrial(ctx context.Context, input *WorkspacePlanInput) (*PlanOutput, error) {
	userID := middleware.GetUserID(ctx)
	if err := requireWorkspaceLevel(ctx, h.db, input.ID, userID, workspaceaccess.LevelAdminister); err != nil {
		return nil, err
	}
	if h.plans == nil {
		return nil, huma.Error409Conflict("this instance has no plans")
	}
	organizationID, err := h.plans.OrganizationOfWorkspace(ctx, input.ID)
	if err != nil {
		return nil, planLoadError(err)
	}
	standing, err := h.plans.ClaimTrial(ctx, organizationID)
	switch {
	case errors.Is(err, postmovoplans.ErrTrialUsed):
		return nil, huma.Error409Conflict("The free trial was already used.")
	case errors.Is(err, postmovoplans.ErrTrialNeedsPlan):
		return nil, huma.Error409Conflict("Choose a plan to start its free trial.")
	case errors.Is(err, postmovoplans.ErrTrialNotNeeded):
		return nil, huma.Error409Conflict("This organization already has a paid plan.")
	case err != nil:
		return nil, huma.Error500InternalServerError("failed to start the trial")
	}
	return h.output(ctx, input.ID, userID, standing)
}

func (h *PlansHandler) set(ctx context.Context, input *SetWorkspacePlanInput) (*PlanOutput, error) {
	userID := middleware.GetUserID(ctx)
	admin, err := isInstanceAdmin(ctx, h.db, userID)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load user")
	}
	if !admin {
		return nil, huma.Error403Forbidden("instance admin access required")
	}
	if h.plans == nil {
		return nil, huma.Error400BadRequest("this instance has no plans")
	}
	organizationID, err := h.plans.OrganizationOfWorkspace(ctx, input.ID)
	if err != nil {
		return nil, planLoadError(err)
	}
	if input.Body.ResetTrial {
		if err := h.plans.ResetTrial(ctx, organizationID); err != nil {
			return nil, huma.Error500InternalServerError("failed to reset the trial")
		}
	}
	standing, err := h.plans.SetPlan(ctx, organizationID, postmovoplans.Plan(input.Body.Plan), input.Body.Channels, input.Body.BillingCycle)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to save the plan")
	}
	return h.output(ctx, input.ID, userID, standing)
}

func (h *PlansHandler) output(ctx context.Context, workspaceID, userID string, standing postmovoplans.Standing) (*PlanOutput, error) {
	connected, locked, err := h.plans.Channels(ctx, standing)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load channels")
	}
	trialAvailable, usedChannel, err := h.plans.TrialOffer(ctx, standing)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load the trial")
	}
	after, err := h.plans.PlanWithoutPayment(ctx, standing.OrganizationID)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load the plan")
	}
	body := PlanBody{
		Enabled: true, Plan: string(standing.Plan), PlanAfter: string(after), PaidChannels: standing.PaidChannels, BillingCycle: standing.BillingCycle,
		Trial: PlanTrial{Available: trialAvailable, UsedChannel: usedChannel, Active: standing.TrialActive, Days: postmovoplans.TrialDays},
		Limits: PlanLimits{
			Channels:                 planLimit(standing.Limits.Channels),
			ScheduledPostsPerChannel: planLimit(standing.Limits.ScheduledPostsPerChannel),
			ScheduledThreads:         planLimit(standing.Limits.ScheduledThreads),
			Users:                    planLimit(standing.Limits.Users),
			Workspaces:               planLimit(standing.Limits.Workspaces),
			Ideas:                    planLimit(standing.Limits.Ideas),
			StorageBytes:             planLimit(standing.Limits.StorageBytes),
			X:                        standing.Limits.X,
			APIKeys:                  planLimit(standing.Limits.APIKeys),
			AppClients:               planLimit(standing.Limits.AppClients),
		},
		ConnectedChannels: connected, LockedAccountIDs: locked,
		CanManage:         requireWorkspaceLevel(ctx, h.db, workspaceID, userID, workspaceaccess.LevelAdminister) == nil,
		CheckoutAvailable: h.billing != nil,
	}
	if body.XPosts, err = planXPosts(ctx, h.plans, standing); err != nil {
		return nil, huma.Error500InternalServerError("failed to load the posts on X")
	}
	if subscription := standing.Subscription; subscription.Live() {
		body.Subscription = &PlanSubscription{Store: string(subscription.Store), Status: subscription.Status, RenewsAt: planTime(subscription.RenewsAt), EndsAt: planTime(subscription.EndsAt)}
	}
	if body.PhoneStores, err = h.phoneStores(ctx, standing, body.CanManage); err != nil {
		return nil, huma.Error500InternalServerError("failed to load the store subscription")
	}
	if standing.TrialActive {
		endsAt := standing.TrialEndsAt
		body.Trial.EndsAt = &endsAt
	}
	if body.Members, err = h.plans.Members(ctx, standing.OrganizationID); err != nil {
		return nil, huma.Error500InternalServerError("failed to load members")
	}
	if body.CanManage {
		contact, err := h.plans.Contact(ctx, standing.OrganizationID, standing.BillingEmail)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load the billing email")
		}
		body.BillingEmail = contact.Email
	}
	return &PlanOutput{Body: body}, nil
}

func planLimit(limit int64) *int64 {
	if limit == postmovoplans.Unlimited {
		return nil
	}
	return &limit
}

func planLoadError(err error) error {
	if errors.Is(err, sql.ErrNoRows) || errors.Is(err, postmovoplans.ErrNoOrganization) {
		return huma.Error404NotFound("workspace has no organization plan")
	}
	return huma.Error500InternalServerError("failed to load the plan")
}

// planCounts are the plan's count limits on ideas, tags and API keys. They
// exist only on an instance with plans.
func planCounts(entitlement any) *postmovoplans.Service {
	plans, _ := entitlement.(*postmovoplans.Service)
	return plans
}

// planCountError turns a count check's answer into the API's error.
func planCountError(err error) error {
	if limit := (*postmovoplans.LimitError)(nil); errors.As(err, &limit) {
		return huma.NewError(http.StatusPaymentRequired, limit.Message)
	}
	if err != nil {
		return huma.Error500InternalServerError("failed to check the plan's limits")
	}
	return nil
}

// checkPlanIdeas applies the plan's idea limit before another idea is saved.
func (h *PublicationHandler) checkPlanIdeas(ctx context.Context, workspaceID string) error {
	plans := planCounts(h.entitlement)
	if plans == nil {
		return nil
	}
	return planCountError(plans.CheckIdeas(ctx, workspaceID))
}

// WithPlans applies the plan's tag limit on an instance with plans.
func (h *TagsHandler) WithPlans(entitlement any) *TagsHandler {
	h.plans = planCounts(entitlement)
	return h
}

// WithPlans applies the plan's API key limit on an instance with plans.
func (h *APITokenHandler) WithPlans(entitlement any) *APITokenHandler {
	h.plans = planCounts(entitlement)
	return h
}

// checkPlanAPIKeys applies the API key limit before another key is made.
func (h *APITokenHandler) checkPlanAPIKeys(ctx context.Context, userID string) error {
	if h.plans == nil {
		return nil
	}
	return planCountError(h.plans.CheckAPIKeys(ctx, userID))
}

// WithPlans keeps new channel groups to paid plans on an instance with plans.
func (h *SocialSetHandler) WithPlans(entitlement any) *SocialSetHandler {
	h.plans = planCounts(entitlement)
	return h
}

// checkPlanChannelGroups applies the plan before another channel group is made.
func (h *SocialSetHandler) checkPlanChannelGroups(ctx context.Context, workspaceID string) error {
	if h.plans == nil {
		return nil
	}
	return planCountError(h.plans.CheckChannelGroups(ctx, workspaceID))
}

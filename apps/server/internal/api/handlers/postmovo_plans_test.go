package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

func TestPlansTrialLimitsAndLockedChannels(t *testing.T) {
	t.Parallel()
	authenticator := workspaceTestAuthenticator{
		"owner-token":    {UserID: "user-1", Email: "user@example.com"},
		"viewer-token":   {UserID: "viewer-1", Email: "viewer@example.com"},
		"operator-token": {UserID: "operator-1", Email: "operator@example.com"},
	}
	srv := newWorkspaceTestServerWithAuthenticator(t, entitlements.NewSelfHostedService(), authenticator)
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	ctx := t.Context()
	start := time.Now().UTC()
	plans := postmovoplans.NewService(srv.db)
	rows := make([]any, 0, 9)
	rows = append(rows,
		&models.User{ID: "viewer-1", Email: "viewer@example.com", PasswordHash: "hash", CreatedAt: start},
		&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "viewer-1", Role: models.WorkspaceRoleViewer},
		&models.User{ID: "operator-1", Email: "operator@example.com", PasswordHash: "hash", IsAdmin: true, CreatedAt: start},
	)
	// Six channels in connection order; the second is on X.
	for index, platform := range []string{"threads", "x", "youtube", "facebook", "tiktok", "linkedin"} {
		rows = append(rows, &models.SocialAccount{
			ID: fmt.Sprintf("channel-%d", index+1), WorkspaceID: "ws-1", Platform: platform,
			AccountID: fmt.Sprintf("a-%d", index+1), AccountUsername: fmt.Sprintf("name%d", index+1), Slug: fmt.Sprintf("s-%d", index+1),
			AccessTokenEnc: []byte("token"), IsActive: true, CreatedAt: start.Add(time.Duration(index) * time.Minute),
		})
	}
	for _, row := range rows {
		_, err := srv.db.NewInsert().Model(row).Exec(ctx)
		require.NoError(t, err)
	}
	NewPlansHandler(srv.db, authenticator, plans).RegisterRoutes(srv.api)

	call := func(method, path, token string, body any) (int, PlanBody) {
		t.Helper()
		var payload bytes.Buffer
		if body != nil {
			require.NoError(t, json.NewEncoder(&payload).Encode(body))
		}
		req := httptest.NewRequestWithContext(ctx, method, "/api/v1/workspaces/ws-1/plan"+path, &payload)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		srv.echo.ServeHTTP(rec, req)
		var out PlanBody
		if rec.Code == http.StatusOK {
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out), rec.Body.String())
		}
		return rec.Code, out
	}

	// Free: three channels without X. The X channel and the newest two are locked.
	code, plan := call(http.MethodGet, "", "viewer-token", nil)
	require.Equal(t, http.StatusOK, code)
	require.True(t, plan.Enabled)
	require.Equal(t, "free", plan.Plan)
	require.Equal(t, "free", plan.PlanAfter)
	require.True(t, plan.Trial.Available)
	require.False(t, plan.CanManage)
	require.EqualValues(t, 3, *plan.Limits.Channels)
	require.EqualValues(t, 10, *plan.Limits.ScheduledPostsPerChannel)
	require.EqualValues(t, 1, *plan.Limits.Users)
	require.EqualValues(t, 1, *plan.Limits.Workspaces)
	require.EqualValues(t, 2<<30, *plan.Limits.StorageBytes)
	require.False(t, plan.Limits.X)
	require.Equal(t, 6, plan.ConnectedChannels)
	require.Equal(t, []string{"channel-2", "channel-5", "channel-6"}, plan.LockedAccountIDs)

	covered, err := plans.ChannelPaid(ctx, "channel-5")
	require.NoError(t, err)
	require.False(t, covered)
	channels, err := plans.Check(ctx, entitlements.Request{WorkspaceID: "ws-1", Limit: entitlements.LimitSocialAccounts, Amount: 1})
	require.NoError(t, err)
	require.False(t, channels.Allowed, "a full Free plan connects no more channels")
	second, err := plans.Check(ctx, entitlements.Request{OrganizationID: "org-1", Limit: entitlements.LimitWorkspaces, Current: 1, Amount: 1})
	require.NoError(t, err)
	require.False(t, second.Allowed, "Free has one workspace")
	connect := func(network string) error {
		return plans.CheckConnecting(ctx, srv.db, "ws-1", []postmovoplans.Channel{{Platform: network, AccountID: "new", Name: "new"}})
	}
	require.ErrorContains(t, connect("x"), "X is part of the paid plans")
	require.NoError(t, connect("threads"))

	// The trial is claimed by an admin, once.
	code, _ = call(http.MethodPost, "/trial", "viewer-token", nil)
	require.Equal(t, http.StatusForbidden, code)
	code, plan = call(http.MethodPost, "/trial", "owner-token", nil)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "team", plan.Plan)
	require.True(t, plan.Trial.Active)
	require.False(t, plan.Trial.Available)
	require.WithinDuration(t, start.AddDate(0, 0, 14), *plan.Trial.EndsAt, time.Minute)
	require.EqualValues(t, 15, *plan.Limits.Channels)
	require.Nil(t, plan.Limits.Workspaces)
	require.True(t, plan.Limits.X)
	require.NoError(t, connect("x"))
	require.Empty(t, plan.LockedAccountIDs)
	require.True(t, plan.CanManage)
	code, _ = call(http.MethodPost, "/trial", "owner-token", nil)
	require.Equal(t, http.StatusConflict, code, "the trial runs once")
	seats, err := plans.Check(ctx, entitlements.Request{WorkspaceID: "ws-1", Limit: entitlements.LimitTeamMembers, Amount: 1})
	require.NoError(t, err)
	require.True(t, seats.Unlimited, "the trial is Team")

	// After 14 days the organization is on Free again, and cannot claim twice.
	_, err = srv.db.NewUpdate().Model((*models.OrganizationPlan)(nil)).
		Set("trial_ends_at = ?", time.Now().UTC().Add(-time.Second)).Where("organization_id = ?", "org-1").Exec(ctx)
	require.NoError(t, err)
	code, plan = call(http.MethodGet, "", "owner-token", nil)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "free", plan.Plan)
	require.False(t, plan.Trial.Active)
	require.False(t, plan.Trial.Available)
	require.Equal(t, []string{"channel-2", "channel-5", "channel-6"}, plan.LockedAccountIDs)
	code, _ = call(http.MethodPost, "/trial", "owner-token", nil)
	require.Equal(t, http.StatusConflict, code)

	// Only the instance admin sets a paid plan. It connects its own channels, or
	// more when they grant them.
	paid := map[string]any{"plan": "essentials", "billing_cycle": "yearly"}
	code, _ = call(http.MethodPut, "", "owner-token", paid)
	require.Equal(t, http.StatusForbidden, code)
	code, plan = call(http.MethodPut, "", "operator-token", paid)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "essentials", plan.Plan)
	require.Equal(t, "yearly", plan.BillingCycle)
	require.EqualValues(t, 5, *plan.Limits.Channels)
	require.EqualValues(t, 1, *plan.Limits.Users)
	require.True(t, plan.Limits.X)
	require.Equal(t, []string{"channel-6"}, plan.LockedAccountIDs)
	paid["channels"] = 7
	code, plan = call(http.MethodPut, "", "operator-token", paid)
	require.Equal(t, http.StatusOK, code)
	require.EqualValues(t, 7, *plan.Limits.Channels)
	require.Empty(t, plan.LockedAccountIDs)
	code, plan = call(http.MethodPut, "", "operator-token", map[string]any{"plan": "agency"})
	require.Equal(t, http.StatusOK, code)
	require.EqualValues(t, 100, *plan.Limits.Channels)
	require.Nil(t, plan.Limits.Users)

	// The instance admin can hand the trial back.
	code, plan = call(http.MethodPut, "", "operator-token", map[string]any{"plan": "free", "reset_trial": true})
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "free", plan.Plan)
	require.True(t, plan.Trial.Available)
}

func TestPlansFreeSchedulingLimits(t *testing.T) {
	t.Parallel()
	srv := newWorkspaceTestServer(t, entitlements.NewSelfHostedService())
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	ctx := t.Context()
	now := time.Now().UTC()
	plans := postmovoplans.NewService(srv.db)
	later := now.Add(48 * time.Hour)
	accounts := []models.SocialAccount{
		{ID: "channel-1", WorkspaceID: "ws-1", Platform: "threads", AccountID: "t-1", AccountUsername: "busy", Slug: "t-1", AccessTokenEnc: []byte("token"), IsActive: true},
		{ID: "channel-2", WorkspaceID: "ws-1", Platform: "youtube", AccountID: "y-1", AccountUsername: "quiet", Slug: "y-1", AccessTokenEnc: []byte("token"), IsActive: true},
	}
	_, err := srv.db.NewInsert().Model(&accounts).Exec(ctx)
	require.NoError(t, err)
	post := func(id, status, channel string, at time.Time, segments int) {
		t.Helper()
		_, err := srv.db.NewInsert().Model(&models.Publication{ID: id, WorkspaceID: "ws-1", CreatedByID: "user-1", Title: id, SourceContent: id, Status: status, ScheduledAt: at}).Exec(ctx)
		require.NoError(t, err)
		_, err = srv.db.NewInsert().Model(&models.Rendition{ID: "r-" + id, PublicationID: id, SocialAccountID: channel, TargetKey: "a", Platform: "threads", Profile: "post", Status: models.RenditionStatusScheduled}).Exec(ctx)
		require.NoError(t, err)
		for position := range segments {
			_, err = srv.db.NewInsert().Model(&models.PublicationSegment{ID: fmt.Sprintf("seg-%s-%d", id, position), PublicationID: id, Position: position, Body: "text"}).Exec(ctx)
			require.NoError(t, err)
		}
	}
	// Nine scheduled posts on the busy channel, one sent, one draft to schedule.
	for index := range 9 {
		post(fmt.Sprintf("scheduled-%d", index), models.PublicationStatusScheduled, "channel-1", later, 1)
	}
	post("sent", models.PublicationStatusPublished, "channel-1", now.Add(-time.Hour), 1)
	post("draft", models.PublicationStatusDraft, "channel-1", time.Time{}, 1)

	require.NoError(t, plans.CheckScheduling(ctx, "draft", later), "the tenth scheduled post fits")
	post("scheduled-9", models.PublicationStatusScheduled, "channel-1", later, 1)
	err = plans.CheckScheduling(ctx, "draft", later)
	var limit *postmovoplans.LimitError
	require.ErrorAs(t, err, &limit)
	require.Contains(t, limit.Message, "busy")
	require.NoError(t, plans.CheckScheduling(ctx, "draft", now.Add(time.Minute)), "sharing now is never held back")
	require.NoError(t, plans.CheckScheduling(ctx, "scheduled-0", later), "a post already scheduled does not count against itself")

	// The aggregate can point to an earlier destination, while this channel's
	// own scheduled destination remains in the future.
	_, err = srv.db.NewUpdate().Model((*models.Publication)(nil)).
		Set("scheduled_at = ?", now.Add(-time.Hour)).Where("id LIKE 'scheduled-%'").Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewUpdate().Model((*models.Rendition)(nil)).
		Set("schedule_override = ?", later).Where("publication_id LIKE 'scheduled-%'").Exec(ctx)
	require.NoError(t, err)
	require.ErrorAs(t, plans.CheckScheduling(ctx, "draft", later), &limit)

	// Each destination counts at its own time: the quiet channel goes out now,
	// the busy one is planned for later and finds its queue full.
	_, err = srv.db.NewInsert().Model(&models.Rendition{ID: "r-draft-quiet", PublicationID: "draft", SocialAccountID: "channel-2", TargetKey: "b", Platform: "youtube", Profile: "post", Status: models.RenditionStatusDraft}).Exec(ctx)
	require.NoError(t, err)
	setOverride := func(id string, at time.Time) {
		t.Helper()
		_, err := srv.db.NewUpdate().Model(&models.Rendition{ID: id, ScheduleOverride: at}).Column("schedule_override").WherePK().Exec(ctx)
		require.NoError(t, err)
	}
	setOverride("r-draft", later)
	require.ErrorAs(t, plans.CheckScheduling(ctx, "draft", now.Add(time.Minute)), &limit)
	// The other way round only the quiet channel waits, and it has room.
	setOverride("r-draft", now.Add(time.Minute))
	setOverride("r-draft-quiet", later)
	require.NoError(t, plans.CheckScheduling(ctx, "draft", now.Add(time.Minute)))
	_, err = srv.db.NewDelete().Model((*models.Rendition)(nil)).Where("id = ?", "r-draft-quiet").Exec(ctx)
	require.NoError(t, err)
	setOverride("r-draft", time.Time{})

	// One scheduled thread across the organization.
	post("thread-1", models.PublicationStatusDraft, "channel-2", time.Time{}, 3)
	post("thread-2", models.PublicationStatusDraft, "channel-2", time.Time{}, 2)
	require.NoError(t, plans.CheckScheduling(ctx, "thread-1", later))
	_, err = srv.db.NewUpdate().Model((*models.Publication)(nil)).Set("status = ?, scheduled_at = ?", models.PublicationStatusScheduled, later).Where("id = ?", "thread-1").Exec(ctx)
	require.NoError(t, err)
	require.ErrorAs(t, plans.CheckScheduling(ctx, "thread-2", later), &limit)

	// The trial lifts both limits.
	_, err = plans.ClaimTrial(ctx, "org-1")
	require.NoError(t, err)
	require.NoError(t, plans.CheckScheduling(ctx, "draft", later))
	require.NoError(t, plans.CheckScheduling(ctx, "thread-2", later))
}

func TestPlansCountLimitsOnIdeasTagsAndAPIKeys(t *testing.T) {
	t.Parallel()
	authenticator := workspaceTestAuthenticator{"web-token": {UserID: "user-1", Email: "user@example.com"}}
	srv := newWorkspaceTestServerWithAuthenticator(t, entitlements.NewSelfHostedService(), authenticator)
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	ctx := t.Context()
	plans := postmovoplans.NewService(srv.db)
	NewTagsHandler(srv.db, authenticator).WithPlans(plans).RegisterRoutes(srv.api)
	NewSocialSetHandler(srv.db, authenticator).WithPlans(plans).RegisterRoutes(srv.api)

	limited := func(err error) string {
		t.Helper()
		var limit *postmovoplans.LimitError
		require.ErrorAs(t, err, &limit)
		return limit.Message
	}

	// Ideas: the Free plan holds 100; the trial lifts the limit.
	_, err := srv.db.NewRaw(`INSERT INTO scratchpad_items (id, workspace_id, text, source_url, source_author, source_excerpt, draft_text)
		SELECT 'idea-' || n, 'ws-1', 'idea', '', '', '', '' FROM generate_series(1, 99) AS n`).Exec(ctx)
	require.NoError(t, err)
	require.NoError(t, plans.CheckIdeas(ctx, "ws-1"))
	_, err = srv.db.NewRaw(`INSERT INTO scratchpad_items (id, workspace_id, text, source_url, source_author, source_excerpt, draft_text)
		VALUES ('idea-last', 'ws-1', 'idea', '', '', '', '')`).Exec(ctx)
	require.NoError(t, err)
	require.Contains(t, limited(plans.CheckIdeas(ctx, "ws-1")), "100 ideas")
	// Channel groups: not on Free; the trial has them.
	group := srv.postJSON(t, "/api/v1/social-sets", map[string]any{"workspace_id": "ws-1", "name": "Launch", "accounts": []any{}}, "web-token")
	require.Equal(t, http.StatusPaymentRequired, group.Code, group.Body.String())
	require.Contains(t, group.Body.String(), "Channel groups come with paid plans")
	_, err = plans.ClaimTrial(ctx, "org-1")
	require.NoError(t, err)
	require.NoError(t, plans.CheckIdeas(ctx, "ws-1"))
	require.NoError(t, plans.CheckChannelGroups(ctx, "ws-1"))

	// Tags: 250 on every plan, the trial included.
	_, err = srv.db.NewRaw(`INSERT INTO content_tags (id, workspace_id, name, normalized_name, color)
		SELECT 'tag-' || n, 'ws-1', 'tag ' || n, 'tag ' || n, 'blue' FROM generate_series(1, ?) AS n`, postmovoplans.MaxTags-1).Exec(ctx)
	require.NoError(t, err)
	tag := func(name string) *httptest.ResponseRecorder {
		return srv.postJSON(t, "/api/v1/tags", map[string]any{"workspace_id": "ws-1", "name": name, "color": "green"}, "web-token")
	}
	rec := tag("Launch")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	rec = tag("One too many")
	require.Equal(t, http.StatusPaymentRequired, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "250 tags")

	// API keys: five that still work; revoked, expired, app-granted and AI assistant ones do not count.
	key := func(id, client string, revoked, expires time.Time) {
		t.Helper()
		scope := "cli:full"
		if id == "assistant" {
			scope = "mcp:full"
		}
		_, err := srv.db.NewInsert().Model(&models.APIToken{
			ID: id, UserID: "user-1", Name: id, ClientID: client, TokenHash: "hash-" + id, TokenPrefix: "op_", Scope: scope,
			RevokedAt: revoked, ExpiresAt: expires,
		}).Exec(ctx)
		require.NoError(t, err)
	}
	now := time.Now().UTC()
	key("revoked", "", now, time.Time{})
	key("expired", "", time.Time{}, now.Add(-time.Hour))
	key("app", "op_app_client", time.Time{}, time.Time{})
	key("assistant", "", time.Time{}, time.Time{})
	for index := range 4 {
		key(fmt.Sprintf("key-%d", index), "", time.Time{}, now.Add(time.Hour))
	}
	require.NoError(t, plans.CheckAPIKeys(ctx, "user-1"))
	key("key-last", "", time.Time{}, time.Time{})
	require.Contains(t, limited(plans.CheckAPIKeys(ctx, "user-1")), "5 API keys")
}

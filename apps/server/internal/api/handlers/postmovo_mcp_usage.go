package handlers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/openpost/backend/internal/services/entitlements"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/services/usage"
)

// get_usage lets AI clients read what a workspace has used this month and
// what its plan still allows.
const mcpToolUsage = "get_usage"

type mcpUsageLimit struct {
	Metric    string `json:"metric" doc:"Usage metric, such as published_posts"`
	Used      int64  `json:"used" doc:"Amount used in the current period"`
	Limit     *int64 `json:"limit,omitempty" doc:"Plan limit; omitted when the plan sets none"`
	Remaining *int64 `json:"remaining,omitempty" doc:"Limit minus used, never below 0; omitted without a limit"`
}

type mcpUsage struct {
	WorkspaceID    string          `json:"workspace_id"`
	OrganizationID string          `json:"organization_id"`
	PlanID         string          `json:"plan_id,omitempty" doc:"Effective plan; empty when no plan is available"`
	Status         string          `json:"status,omitempty" doc:"Subscription status; empty without a subscription"`
	PeriodStart    string          `json:"period_start,omitempty" doc:"UTC start of the period the counters cover"`
	Metrics        []mcpUsageLimit `json:"metrics" doc:"Usage and limits by metric; empty when no plan is available"`
}

func mcpUsageTool() mcpOperationDefinition {
	return mcpOperationDescriptor(map[string]any{
		"name":  mcpToolUsage,
		"title": "Get usage",
		"description": "Read a workspace's plan, what it has used this month and what remains, before creating or publishing many posts. " +
			"Returns the plan, the period start and each metric's used, limit and remaining values; deployments without a plan may return no metrics.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"workspace_id": map[string]any{"type": "string", "description": "Workspace ID returned by list_workspaces."},
			},
			"required":             []string{"workspace_id"},
			"additionalProperties": false,
		},
	}, mcpOperationQuery, false, false)
}

func (h *MCPHandler) getUsage(ctx context.Context, userID string, args map[string]any) (any, *mcpError) {
	var input struct {
		WorkspaceID string `json:"workspace_id"`
	}
	if err := decodeMCPArguments(args, &input); err != nil || strings.TrimSpace(input.WorkspaceID) == "" {
		return nil, &mcpError{Code: -32602, Message: "invalid get_usage arguments: workspace_id is required"}
	}
	if rpcErr := h.ensureWorkspaceAccess(ctx, userID, input.WorkspaceID); rpcErr != nil {
		return nil, rpcErr
	}
	var organizationID string
	err := h.db.NewSelect().Table("workspaces").Column("organization_id").
		Where("id = ?", input.WorkspaceID).Scan(ctx, &organizationID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, &mcpError{Code: -32602, Message: "workspace not found"}
	}
	if err != nil {
		return nil, &mcpError{Code: -32603, Message: "failed to load the workspace"}
	}
	plans := planCounts(h.entitlement)
	if plans == nil {
		return mcpUsageResult(mcpUsage{WorkspaceID: input.WorkspaceID, OrganizationID: organizationID, Metrics: []mcpUsageLimit{}}), nil
	}
	result, err := h.postmovoUsage(ctx, plans, organizationID, input.WorkspaceID)
	if err != nil {
		return nil, &mcpError{Code: -32603, Message: "failed to load usage"}
	}
	return mcpUsageResult(result), nil
}

func (h *MCPHandler) postmovoUsage(ctx context.Context, plans *postmovoplans.Service, organizationID, workspaceID string) (mcpUsage, error) {
	standing, err := plans.Standing(ctx, organizationID)
	if err != nil {
		return mcpUsage{}, err
	}
	connected, _, err := plans.Channels(ctx, standing)
	if err != nil {
		return mcpUsage{}, err
	}
	members, err := plans.Members(ctx, organizationID)
	if err != nil {
		return mcpUsage{}, err
	}
	stored, err := plans.StoredBytes(ctx, organizationID)
	if err != nil {
		return mcpUsage{}, err
	}
	now := time.Now().UTC()
	monthly, err := h.usage.SnapshotOrganizationMonthly(ctx, organizationID, now)
	if err != nil {
		return mcpUsage{}, err
	}
	used := make(map[string]int64, len(monthly)+3)
	for metric, value := range monthly {
		used[string(metric)] = value
	}
	used[string(entitlements.LimitSocialAccounts)] = int64(connected)
	used[string(entitlements.LimitTeamMembers)] = int64(members)
	used[string(entitlements.LimitMediaBytesStored)] = stored
	limits := map[string]int64{string(entitlements.LimitMediaBytesStored): standing.Limits.StorageBytes}
	if standing.Limits.Channels != postmovoplans.Unlimited {
		limits[string(entitlements.LimitSocialAccounts)] = standing.Limits.Channels
	}
	if standing.Limits.Users != postmovoplans.Unlimited {
		limits[string(entitlements.LimitTeamMembers)] = standing.Limits.Users
	}
	if standing.Limits.XPosts > 0 {
		onX, err := plans.XPosts(ctx, standing)
		if err != nil {
			return mcpUsage{}, err
		}
		used["x_posts"], limits["x_posts"] = onX.Used, onX.Limit
		used["x_replies"], limits["x_replies"] = onX.RepliesRead, onX.RepliesLimit
		if onX.Packs {
			used["x_posts_with_link"], limits["x_posts_with_link"] = onX.LinksUsed, onX.LinksBought
		}
	}
	status := standing.Subscription.Status
	if standing.TrialActive {
		status = "trialing"
	}
	return mcpUsage{
		WorkspaceID: workspaceID, OrganizationID: organizationID,
		PlanID: string(standing.Plan), Status: status,
		PeriodStart: usage.MonthStart(now).Format(time.RFC3339),
		Metrics:     usageMetrics(used, limits),
	}, nil
}

func mcpUsageResult(result mcpUsage) map[string]any {
	message := fmt.Sprintf("Usage for plan %s since %s.", result.PlanID, result.PeriodStart)
	switch result.PlanID {
	case "":
		message = "No subscription: this workspace has no usage limits to report."
	case string(postmovoplans.None):
		message = "No plan yet: prepare posts freely. Publishing and scheduling need a plan, which the owner picks in PostMovo."
	}
	return map[string]any{
		"content":           []mcpContent{{Type: "text", Text: message}},
		"structuredContent": result,
	}
}

func usageMetrics(used, limits map[string]int64) []mcpUsageLimit {
	keys := make(map[string]struct{}, len(used)+len(limits))
	for key := range used {
		keys[key] = struct{}{}
	}
	for key := range limits {
		keys[key] = struct{}{}
	}
	metrics := make([]mcpUsageLimit, 0, len(keys))
	for key := range keys {
		metric := mcpUsageLimit{Metric: key, Used: used[key]}
		if limit, ok := limits[key]; ok {
			remaining := max(limit-metric.Used, 0)
			metric.Limit, metric.Remaining = &limit, &remaining
		}
		metrics = append(metrics, metric)
	}
	sort.Slice(metrics, func(i, j int) bool { return metrics[i].Metric < metrics[j].Metric })
	return metrics
}

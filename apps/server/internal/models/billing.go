package models

import (
	"time"

	"github.com/uptrace/bun"
)

type UsageCounter struct {
	bun.BaseModel `bun:"table:usage_counters"`

	WorkspaceID string    `bun:",pk" json:"workspace_id"`
	Metric      string    `bun:",pk" json:"metric"`
	PeriodStart time.Time `bun:",pk" json:"period_start"`
	Value       int64     `bun:",notnull,default:0" json:"value"`
	CreatedAt   time.Time `bun:",nullzero,notnull,default:current_timestamp" json:"created_at"`
	UpdatedAt   time.Time `bun:",nullzero,notnull,default:current_timestamp" json:"updated_at"`
}

// ProviderUsageEvent is an immutable estimate of a confirmed successful hosted
// provider request. OperationKey makes one confirmed request idempotent without
// retaining post text, provider responses, or credentials.
type ProviderUsageEvent struct {
	bun.BaseModel `bun:"table:provider_usage_events"`

	ID               string    `bun:",pk" json:"id"`
	WorkspaceID      string    `bun:",notnull" json:"workspace_id"`
	Provider         string    `bun:",notnull" json:"provider"`
	Operation        string    `bun:",notnull" json:"operation"`
	OperationKey     string    `bun:",notnull,unique" json:"operation_key"`
	Units            int64     `bun:",notnull" json:"units"`
	UnitCostMicrousd int64     `bun:",notnull" json:"unit_cost_microusd"`
	CostMicrousd     int64     `bun:",notnull" json:"cost_microusd"`
	OccurredAt       time.Time `bun:",notnull" json:"occurred_at"`
	CreatedAt        time.Time `bun:",nullzero,notnull,default:current_timestamp" json:"created_at"`
}

// ProviderUsageReservation holds the bounded cost exposure for an in-flight or
// ambiguous provider request. It is mutable operational state, not billable
// usage, and is removed after a confirmed success or definite failure.
type ProviderUsageReservation struct {
	bun.BaseModel `bun:"table:provider_usage_reservations"`

	OperationKey     string    `bun:",pk" json:"operation_key"`
	WorkspaceID      string    `bun:",notnull" json:"workspace_id"`
	Provider         string    `bun:",notnull" json:"provider"`
	Operation        string    `bun:",notnull" json:"operation"`
	State            string    `bun:",notnull" json:"state"`
	Units            int64     `bun:",notnull" json:"units"`
	UnitCostMicrousd int64     `bun:",notnull" json:"unit_cost_microusd"`
	CostMicrousd     int64     `bun:",notnull" json:"cost_microusd"`
	OccurredAt       time.Time `bun:",notnull" json:"occurred_at"`
	CreatedAt        time.Time `bun:",nullzero,notnull,default:current_timestamp" json:"created_at"`
	UpdatedAt        time.Time `bun:",nullzero,notnull,default:current_timestamp" json:"updated_at"`
}

// ProviderUsagePeriodCounter is a monthly projection of immutable confirmed
// usage events plus active reservations. It can be rebuilt from both sources.
type ProviderUsagePeriodCounter struct {
	bun.BaseModel `bun:"table:provider_usage_period_counters"`

	WorkspaceID        string    `bun:",pk" json:"workspace_id"`
	PeriodStart        time.Time `bun:",pk" json:"period_start"`
	Provider           string    `bun:",pk" json:"provider"`
	Operation          string    `bun:",pk" json:"operation"`
	EventCount         int64     `bun:",notnull,default:0" json:"event_count"`
	Units              int64     `bun:",notnull,default:0" json:"units"`
	CostMicrousd       int64     `bun:",notnull,default:0" json:"cost_microusd"`
	ReservedEventCount int64     `bun:",notnull,default:0" json:"reserved_event_count"`
	ReservedUnits      int64     `bun:",notnull,default:0" json:"reserved_units"`
	ReservedMicrousd   int64     `bun:"reserved_cost_microusd,notnull,default:0" json:"reserved_cost_microusd"`
	CreatedAt          time.Time `bun:",nullzero,notnull,default:current_timestamp" json:"created_at"`
	UpdatedAt          time.Time `bun:",nullzero,notnull,default:current_timestamp" json:"updated_at"`
}

type MCPToolCall struct {
	bun.BaseModel `bun:"table:mcp_tool_calls"`

	ID                string    `bun:",pk" json:"id"`
	UserID            string    `bun:",notnull" json:"user_id"`
	WorkspaceID       string    `bun:",nullzero" json:"workspace_id"`
	ClientID          string    `bun:",nullzero" json:"client_id"`
	ClientName        string    `json:"client_name"`
	ClientScope       string    `json:"client_scope"`
	ClientTokenPrefix string    `json:"client_token_prefix"`
	ToolName          string    `bun:",notnull" json:"tool_name"`
	Status            string    `bun:",notnull" json:"status"`
	ErrorMessage      string    `json:"error_message"`
	DurationMs        int64     `bun:",notnull,default:0" json:"duration_ms"`
	CreatedAt         time.Time `bun:",nullzero,notnull,default:current_timestamp" json:"created_at"`
}

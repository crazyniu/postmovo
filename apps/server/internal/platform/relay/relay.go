// Package relay lists the calls a self-hosted PostMovo makes through channels
// that are signed in on PostMovo's cloud. The network's token never leaves the
// cloud: a call names a method of the network's own adapter, the cloud runs it
// there and sends back the result. Both servers use this one list, and the JSON
// of the platform types is what travels between them.
package relay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/openpost/backend/internal/platform"
)

// Channel is the account a call runs on, as the server holding its sign-in
// knows it.
type Channel struct {
	AccessToken     string
	WorkspaceID     string
	ExternalID      string
	GrantedScopes   string
	CapabilityState map[string]string
}

var (
	// ErrUnknownCall means the list has no call of that name.
	ErrUnknownCall = errors.New("unknown relay call")
	// ErrInput means a call's input is not what the call takes.
	ErrInput = errors.New("the relay call's input is not valid")
	// ErrUnsupported means the channel's network has no such feature.
	ErrUnsupported = errors.New("the network does not support this call")
)

type runner struct {
	writes bool
	run    func(ctx context.Context, adapter platform.Adapter, channel Channel, input json.RawMessage) (any, error)
}

var runners = map[string]runner{}

// Call is one entry of the list.
type Call[In, Out any] struct{ name string }

// reads defines a call that changes nothing on the network.
func reads[Feature, In, Out any](name string, run func(context.Context, Feature, Channel, In) (Out, error)) Call[In, Out] {
	return define(name, false, run)
}

// writes defines a call people can see the result of.
func writes[Feature, In, Out any](name string, run func(context.Context, Feature, Channel, In) (Out, error)) Call[In, Out] {
	return define(name, true, run)
}

func define[Feature, In, Out any](name string, changes bool, run func(context.Context, Feature, Channel, In) (Out, error)) Call[In, Out] {
	runners[name] = runner{writes: changes, run: func(ctx context.Context, adapter platform.Adapter, channel Channel, raw json.RawMessage) (any, error) {
		feature, ok := adapter.(Feature)
		if !ok {
			return nil, ErrUnsupported
		}
		var input In
		if err := json.Unmarshal(raw, &input); err != nil {
			return nil, ErrInput
		}
		return run(ctx, feature, channel, input)
	}}
	return Call[In, Out]{name: name}
}

// Writes reports whether a call changes something on the network, and whether
// the list has it at all.
func Writes(name string) (changes, known bool) {
	call, known := runners[name]
	return call.writes, known
}

// Run makes a call on the server that holds the channel's sign-in.
func Run(ctx context.Context, name string, adapter platform.Adapter, channel Channel, input json.RawMessage) (any, error) {
	call, known := runners[name]
	if !known {
		return nil, ErrUnknownCall
	}
	return call.run(ctx, adapter, channel, input)
}

// CallAnswer is what a call sends back: its result, or why the network's
// adapter failed.
type CallAnswer struct {
	Result  json.RawMessage `json:"result,omitempty"`
	Failure *CallFailure    `json:"failure,omitempty"`
}

// ChannelInfo describes a channel to the other server.
type ChannelInfo struct {
	ID              string            `json:"id"`
	Platform        string            `json:"platform"`
	ExternalID      string            `json:"external_id"`
	Username        string            `json:"username"`
	DisplayName     string            `json:"display_name,omitempty"`
	AvatarURL       string            `json:"avatar_url,omitempty"`
	InstanceURL     string            `json:"instance_url,omitempty"`
	GrantedScopes   string            `json:"granted_scopes,omitempty"`
	CapabilityState map[string]string `json:"capability_state,omitempty"`
	NeedsReconnect  bool              `json:"needs_reconnect"`
}

// Transport takes a call to the server that holds the channel's sign-in. It
// answers a failed call with the error the adapter there returned.
type Transport interface {
	Relay(ctx context.Context, accountID, call string, input any) (json.RawMessage, error)
}

// Do makes the call from the other server.
func (c Call[In, Out]) Do(ctx context.Context, transport Transport, accountID string, input In) (Out, error) {
	var out Out
	raw, err := transport.Relay(ctx, accountID, c.name, input)
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, fmt.Errorf("reading the answer to %s: %w", c.name, err)
	}
	return out, nil
}

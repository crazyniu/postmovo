package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/openpost/backend/internal/services/externalapps"
	"github.com/openpost/backend/internal/services/mcpoauth"
	"github.com/openpost/backend/internal/services/ratelimit"
)

// oauthCapabilities is the single source of truth for what the authorization
// server supports. Discovery metadata advertises it and dynamic client
// registration validates against it, so the two cannot drift.
type oauthCapabilities struct {
	ResponseTypes            []string
	GrantTypes               []string
	TokenEndpointAuthMethods []string
	CodeChallengeMethods     []string
	// Scopes are the scopes a registered client can hold and be authorized for.
	// Includes mcp:read and mcp:full, which the MCP protected-resource metadata
	// also advertises.
	Scopes []string
}

const (
	authMethodNone              = "none"
	authMethodClientSecretPost  = "client_secret_post"
	authMethodClientSecretBasic = "client_secret_basic"
	grantAuthorizationCode      = "authorization_code"
	grantRefreshToken           = "refresh_token"
	responseTypeCode            = "code"
)

func supportedOAuthCapabilities() oauthCapabilities {
	return oauthCapabilities{
		ResponseTypes:            []string{responseTypeCode},
		GrantTypes:               []string{grantAuthorizationCode, grantRefreshToken},
		TokenEndpointAuthMethods: []string{authMethodNone, authMethodClientSecretPost, authMethodClientSecretBasic},
		CodeChallengeMethods:     []string{mcpoauth.CodeChallengeMethodS256},
		Scopes:                   externalapps.SupportedScopes(),
	}
}

// RFC 7591 section 2: unrecognized metadata is ignored, so this struct lists
// only the fields OpenPost acts on and is decoded without DisallowUnknownFields.
type dynamicClientRegistrationRequest struct {
	ClientName              string   `json:"client_name"`
	RedirectURIs            []string `json:"redirect_uris"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	Scope                   string   `json:"scope"`
	GrantTypes              []string `json:"grant_types"`
	ResponseTypes           []string `json:"response_types"`
}

// register answers RFC 7591. A tool for the MCP server gets a client ID that
// needs no storage. An application that names REST scopes is stored, where the
// operator allows it.
func (h *MCPOAuthHandler) register(c echo.Context) error {
	request, err := decodeRegistrationRequest(http.MaxBytesReader(c.Response().Writer, c.Request().Body, 64*1024))
	if err != nil {
		return h.invalidClientMetadata(c, "%s", err)
	}
	metadata, err := validateRegistrationMetadata(request)
	if err != nil {
		return h.invalidClientMetadata(c, "%s", err)
	}
	if len(metadata.scopes) == 0 {
		return h.registerMCPClient(c, request)
	}
	return h.registerExternalApplication(c, request, metadata)
}

func (h *MCPOAuthHandler) invalidClientMetadata(c echo.Context, format string, args ...any) error {
	return h.oauthError(c, http.StatusBadRequest, "invalid_client_metadata", fmt.Sprintf(format, args...))
}

// registerMCPClient answers with what the server honors, not with an echo of
// the request (RFC 7591 section 3.2.1): the client is public and may ask for
// every MCP scope, because the person sees and decides on the consent page.
func (h *MCPOAuthHandler) registerMCPClient(c echo.Context, request dynamicClientRegistrationRequest) error {
	clientID, err := h.service.RegisterClient(request.ClientName, request.RedirectURIs)
	if err != nil {
		return h.invalidClientMetadata(c, "client_name can have up to 120 characters, and redirect_uris must list the HTTPS or http://localhost addresses the client returns to, without fragments or credentials")
	}
	return c.JSON(http.StatusCreated, map[string]any{
		"client_id": clientID, "client_id_issued_at": time.Now().Unix(),
		"client_name": request.ClientName, "redirect_uris": request.RedirectURIs,
		"token_endpoint_auth_method": authMethodNone,
		"grant_types":                []string{grantAuthorizationCode, grantRefreshToken}, "response_types": []string{responseTypeCode},
		"scope": externalapps.ScopeMCPRead + " " + externalapps.ScopeMCPFull,
	})
}

func (h *MCPOAuthHandler) registerExternalApplication(c echo.Context, request dynamicClientRegistrationRequest, metadata registrationMetadata) error {
	if h.externalApps == nil || !h.externalApps.DynamicRegistrationEnabled() {
		return h.oauthError(c, http.StatusForbidden, "access_denied", "Dynamic client registration is disabled")
	}
	if h.limiter == nil {
		return h.oauthError(c, http.StatusServiceUnavailable, "temporarily_unavailable", "Dynamic client registration is not available")
	}
	switch err := h.limiter.Check("oauth-register:"+registrationClientIP(c), dynamicClientRegistrationsPerHour, time.Hour); {
	case errors.Is(err, ratelimit.ErrUnavailable):
		return h.oauthError(c, http.StatusServiceUnavailable, "temporarily_unavailable", "PostMovo is busy. Try again in a moment.")
	case err != nil:
		return h.oauthError(c, http.StatusTooManyRequests, "temporarily_unavailable", "Dynamic client registration is rate limited")
	}
	registered, err := h.externalApps.RegisterDynamicApplication(c.Request().Context(), externalapps.RegisterApplicationInput{
		Name: request.ClientName, ClientType: metadata.clientType, RedirectURIs: request.RedirectURIs, AllowedScopes: metadata.scopes,
	})
	if err != nil {
		switch {
		case errors.Is(err, externalapps.ErrInvalidScope):
			return h.invalidClientMetadata(c, "Unsupported scope")
		case errors.Is(err, externalapps.ErrInvalidRequest):
			return h.invalidClientMetadata(c, "client_name must be 1 to 120 characters and redirect_uris must list 1 to 10 HTTPS or http://localhost redirect URLs without fragments or credentials")
		default:
			return h.invalidClientMetadata(c, "Invalid client metadata")
		}
	}
	return c.JSON(http.StatusCreated, map[string]any{
		"client_id": registered.Application.ClientID, "client_secret": registered.ClientSecret,
		"client_id_issued_at": registered.Application.CreatedAt.Unix(),
		"client_name":         registered.Application.Name, "redirect_uris": request.RedirectURIs,
		"token_endpoint_auth_method": metadata.authMethod,
		"grant_types":                metadata.grantTypes, "response_types": metadata.responseTypes,
		"scope": registered.Application.AllowedScopes,
	})
}

// registrationMetadata is client metadata that passed validation, with
// defaults applied. It has no scopes when the client is here for the MCP server.
type registrationMetadata struct {
	clientType, authMethod            string
	grantTypes, responseTypes, scopes []string
}

// decodeRegistrationRequest reads one JSON object. Unknown members are ignored
// (RFC 7591 section 2); a member with the wrong type is named in the error.
func decodeRegistrationRequest(body io.Reader) (dynamicClientRegistrationRequest, error) {
	var request dynamicClientRegistrationRequest
	decoder := json.NewDecoder(body)
	if err := decoder.Decode(&request); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) && typeErr.Field != "" {
			return request, fmt.Errorf("client metadata field %s has the wrong type", typeErr.Field)
		}
		return request, errors.New("client metadata must be a JSON object")
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return request, errors.New("client metadata must be a single JSON object")
	}
	return request, nil
}

// validateRegistrationMetadata checks the request against what discovery
// advertises and names the first value it rejects.
func validateRegistrationMetadata(request dynamicClientRegistrationRequest) (registrationMetadata, error) {
	capabilities := supportedOAuthCapabilities()
	metadata := registrationMetadata{clientType: externalapps.ClientTypePublic, authMethod: request.TokenEndpointAuthMethod}
	if metadata.authMethod == "" {
		metadata.authMethod = authMethodNone
	}
	if !slices.Contains(capabilities.TokenEndpointAuthMethods, metadata.authMethod) {
		return metadata, fmt.Errorf("unsupported token_endpoint_auth_method %q; supported: %s", metadata.authMethod, strings.Join(capabilities.TokenEndpointAuthMethods, " "))
	}
	if metadata.authMethod != authMethodNone {
		metadata.clientType = externalapps.ClientTypeConfidential
	}
	var err error
	requestedGrants, err := registeredValues("grant_types", request.GrantTypes, capabilities.GrantTypes)
	if err != nil {
		return metadata, err
	}
	if !slices.Contains(requestedGrants, grantAuthorizationCode) {
		return metadata, fmt.Errorf("grant_types must include %s", grantAuthorizationCode)
	}
	// Every registered client can use every supported grant, so the response
	// states the grants the server honors rather than echoing a narrower
	// request (RFC 7591 section 3.2.1 lets the server replace values).
	metadata.grantTypes = slices.Clone(capabilities.GrantTypes)
	if metadata.responseTypes, err = registeredValues("response_types", request.ResponseTypes, capabilities.ResponseTypes); err != nil {
		return metadata, err
	}
	if metadata.scopes = restScopes(strings.Fields(request.Scope)); len(metadata.scopes) == 0 {
		return metadata, nil
	}
	if unsupported := unsupportedValues(metadata.scopes, capabilities.Scopes); len(unsupported) > 0 {
		return metadata, fmt.Errorf("unsupported scope %s; supported: %s", strings.Join(unsupported, " "), strings.Join(capabilities.Scopes, " "))
	}
	return metadata, nil
}

// restScopes returns the scopes of an application for the REST API, and none
// for a client that names an MCP scope or nothing this server knows. The two
// never go together: an AI tool that asks for everything gets the MCP server.
func restScopes(requested []string) []string {
	known := 0
	for _, scope := range requested {
		if scope == externalapps.ScopeMCPRead || scope == externalapps.ScopeMCPFull {
			return nil
		}
		if slices.Contains(externalapps.SupportedScopes(), scope) {
			known++
		}
	}
	if known == 0 {
		return nil
	}
	return requested
}

// registeredValues returns the requested values after checking each is
// supported, or all supported values when the client sent none.
func registeredValues(field string, requested, supported []string) ([]string, error) {
	if len(requested) == 0 {
		return slices.Clone(supported), nil
	}
	if unsupported := unsupportedValues(requested, supported); len(unsupported) > 0 {
		return nil, fmt.Errorf("unsupported %s %s; supported: %s", field, strings.Join(unsupported, " "), strings.Join(supported, " "))
	}
	return requested, nil
}

func unsupportedValues(requested, supported []string) []string {
	var unsupported []string
	for _, value := range requested {
		if !slices.Contains(supported, value) && !slices.Contains(unsupported, value) {
			unsupported = append(unsupported, value)
		}
	}
	return unsupported
}

// registrationClientIP keys the registration limit on the client the
// trusted-proxy policy resolved, and on the peer address without that policy.
func registrationClientIP(c echo.Context) string {
	if c.Echo() != nil && c.Echo().IPExtractor != nil {
		if ip := strings.TrimSpace(c.RealIP()); ip != "" {
			return ip
		}
	}
	return registrationPeerIP(c.Request())
}

func registrationPeerIP(request *http.Request) string {
	if request == nil {
		return "unknown"
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(request.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	if host = strings.TrimSpace(request.RemoteAddr); host != "" {
		return host
	}
	return "unknown"
}

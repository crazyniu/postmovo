package mfa

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/go-webauthn/webauthn/protocol"
	wa "github.com/go-webauthn/webauthn/webauthn"
)

// PostMovo fork: the admin console runs on a host of its own. Browsers tie a
// passkey to the host it was made on, so the console is a second relying party.
// Accounts, sessions and the other second factors stay the same.

type consoleKey struct{}

// WithConsole marks a request that came through the admin console.
func WithConsole(ctx context.Context) context.Context {
	return context.WithValue(ctx, consoleKey{}, true)
}

// AddConsole makes the service create and accept passkeys on the console's
// origin as well.
func (s *Service) AddConsole(origin string) error {
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Hostname() == "" || origin != parsed.Scheme+"://"+parsed.Host {
		return fmt.Errorf("the admin console origin must look like https://admin.example.com")
	}
	console, err := wa.New(&wa.Config{
		RPDisplayName: s.issuer + " Admin",
		RPID:          parsed.Hostname(),
		RPOrigins:     []string{origin},
	})
	if err != nil {
		return err
	}
	s.console = console
	return nil
}

// relyingParty is the host whose passkeys the request can use.
func (s *Service) relyingParty(ctx context.Context) *wa.WebAuthn {
	if fromConsole, _ := ctx.Value(consoleKey{}).(bool); fromConsole && s.console != nil {
		return s.console
	}
	return s.webAuthn
}

// startedBy is the host a ceremony began on, which must also finish it.
func (s *Service) startedBy(session wa.SessionData) *wa.WebAuthn {
	if s.console != nil && session.RelyingPartyID == s.console.Config.RPID {
		return s.console
	}
	return s.webAuthn
}

// registrationOptions asks the console's passkeys for what signing in with a
// passkey alone needs: the account stored in the passkey, and the person
// confirmed by a fingerprint, face or PIN.
func (s *Service) registrationOptions(ctx context.Context) wa.RegistrationOption {
	selection := protocol.AuthenticatorSelection{
		ResidentKey:      protocol.ResidentKeyRequirementPreferred,
		UserVerification: protocol.VerificationPreferred,
	}
	if s.console != nil && s.relyingParty(ctx) == s.console {
		selection.ResidentKey = protocol.ResidentKeyRequirementRequired
		selection.RequireResidentKey = protocol.ResidentKeyRequired()
		selection.UserVerification = protocol.VerificationRequired
	}
	return wa.WithAuthenticatorSelection(selection)
}

// BeginPasskeySignIn starts a sign-in with nothing but a passkey: the passkey
// names the account, and the device confirms the person.
func (s *Service) BeginPasskeySignIn(ctx context.Context) (*protocol.CredentialAssertion, *wa.SessionData, error) {
	return s.relyingParty(ctx).BeginDiscoverableLogin(wa.WithUserVerification(protocol.VerificationRequired))
}

// FinishPasskeySignIn checks the passkey's answer against the account it names.
func (s *Service) FinishPasskeySignIn(
	session wa.SessionData,
	rawAssertion json.RawMessage,
	account func(userID string) (*WebAuthnUser, error),
) (*wa.Credential, error) {
	request, err := jsonRequest(rawAssertion)
	if err != nil {
		return nil, err
	}
	_, credential, err := s.startedBy(session).FinishPasskeyLogin(
		func(_, userHandle []byte) (wa.User, error) { return account(string(userHandle)) },
		session,
		request,
	)
	return credential, err
}

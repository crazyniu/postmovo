package platform

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcec/v2/schnorr"
	"github.com/coder/websocket"
	"github.com/openpost/backend/internal/textutil"
)

// NostrAdapter signs notes with the person's own key and hands them to
// several public relays. A Nostr account is a key pair: there is no server to
// ask for permission, so the private key is the stored token.
type NostrAdapter struct {
	BaseAdapter
	relays    []string
	mediaHost string
}

// Relays that take notes from everyone without payment, checked 2026-12-22.
var nostrRelays = []string{"wss://relay.damus.io", "wss://nos.lol", "wss://relay.primal.net", "wss://relay.snort.social"}

const (
	nostrKindProfile     = 0
	nostrKindNote        = 1
	nostrKindDelete      = 5
	nostrKindBlossomAuth = 24242
	nostrRelayTimeout    = 12 * time.Second
	nostrRelayReadLimit  = 512 * 1024
)

func NewNostrAdapter() *NostrAdapter {
	return &NostrAdapter{relays: nostrRelays, mediaHost: "https://blossom.primal.net"}
}

func (*NostrAdapter) AuthorizationGrantDescriptor() AuthorizationGrantDescriptor {
	return credentialGrantDescriptor(providerNostr, "nostr_private_key")
}

func (*NostrAdapter) CredentialFields() []CredentialField {
	return []CredentialField{{Key: "private_key", Kind: "password"}}
}

func (*NostrAdapter) ExchangeCode(context.Context, string, map[string]string) (*TokenResult, error) {
	return nil, errNoOAuthRedirect("Nostr")
}

func (n *NostrAdapter) ConnectWithCredentials(ctx context.Context, values map[string]string) (*CredentialConnection, error) {
	secret, err := nostrSecretHex(values["private_key"])
	if err != nil {
		return nil, err
	}
	profile, err := n.GetProfile(ctx, secret)
	if err != nil {
		return nil, err
	}
	return &CredentialConnection{Token: &TokenResult{AccessToken: secret, TokenType: "nostr"}, Profile: profile}, nil
}

// nostrSecretHex accepts the two forms apps export: "nsec1…" and 64 hex
// digits. A public key gets its own answer, because that is the usual mix-up.
func nostrSecretHex(raw string) (string, error) {
	value := strings.ToLower(strings.TrimSpace(raw))
	if strings.HasPrefix(value, "npub1") {
		return "", &CredentialError{Message: "This is the public key. Enter the private key, which starts with nsec1."}
	}
	if strings.HasPrefix(value, "nsec1") {
		data, err := decodeNIP19(value, "nsec")
		if err != nil {
			return "", &CredentialError{Message: "This private key is incomplete. Copy it again; it starts with nsec1."}
		}
		value = hex.EncodeToString(data)
	}
	if _, err := nostrPrivateKey(value); err != nil {
		return "", &CredentialError{Message: "Enter a Nostr private key: nsec1… or 64 hex digits."}
	}
	return value, nil
}

func nostrPrivateKey(secret string) (*btcec.PrivateKey, error) {
	data, err := hex.DecodeString(secret)
	if err != nil || len(data) != 32 {
		return nil, errors.New("invalid Nostr private key")
	}
	var scalar btcec.ModNScalar
	if overflow := scalar.SetByteSlice(data); overflow || scalar.IsZero() {
		return nil, errors.New("invalid Nostr private key")
	}
	key, _ := btcec.PrivKeyFromBytes(data)
	return key, nil
}

func nostrPublicKey(key *btcec.PrivateKey) string {
	return hex.EncodeToString(schnorr.SerializePubKey(key.PubKey()))
}

type nostrEvent struct {
	ID        string     `json:"id"`
	PubKey    string     `json:"pubkey"`
	CreatedAt int64      `json:"created_at"`
	Kind      int        `json:"kind"`
	Tags      [][]string `json:"tags"`
	Content   string     `json:"content"`
	Sig       string     `json:"sig"`
}

// nostrQuote writes a string the way NIP-01 hashes it: seven characters are
// escaped and everything else stays as it is. encoding/json escapes more, and
// relays would then refuse the event's ID.
func nostrQuote(out *bytes.Buffer, text string) {
	out.WriteByte('"')
	for _, r := range text {
		switch r {
		case '"':
			out.WriteString(`\"`)
		case '\\':
			out.WriteString(`\\`)
		case '\n':
			out.WriteString(`\n`)
		case '\r':
			out.WriteString(`\r`)
		case '\t':
			out.WriteString(`\t`)
		case '\b':
			out.WriteString(`\b`)
		case '\f':
			out.WriteString(`\f`)
		default:
			out.WriteRune(r)
		}
	}
	out.WriteByte('"')
}

func (e *nostrEvent) hash() [32]byte {
	var out bytes.Buffer
	out.WriteString("[0,")
	nostrQuote(&out, e.PubKey)
	out.WriteString("," + strconv.FormatInt(e.CreatedAt, 10) + "," + strconv.Itoa(e.Kind) + ",[")
	for i, tag := range e.Tags {
		if i > 0 {
			out.WriteByte(',')
		}
		out.WriteByte('[')
		for j, value := range tag {
			if j > 0 {
				out.WriteByte(',')
			}
			nostrQuote(&out, value)
		}
		out.WriteByte(']')
	}
	out.WriteString("],")
	nostrQuote(&out, e.Content)
	out.WriteByte(']')
	return sha256.Sum256(out.Bytes())
}

func signNostrEvent(secret string, kind int, tags [][]string, content string, at time.Time) (*nostrEvent, error) {
	key, err := nostrPrivateKey(secret)
	if err != nil {
		return nil, err
	}
	if tags == nil {
		tags = [][]string{}
	}
	event := &nostrEvent{PubKey: nostrPublicKey(key), CreatedAt: at.Unix(), Kind: kind, Tags: tags, Content: strings.ToValidUTF8(content, "")}
	digest := event.hash()
	signature, err := schnorr.Sign(key, digest[:])
	if err != nil {
		return nil, fmt.Errorf("signing Nostr event: %w", err)
	}
	event.ID, event.Sig = hex.EncodeToString(digest[:]), hex.EncodeToString(signature.Serialize())
	return event, nil
}

func (e *nostrEvent) valid() bool {
	digest := e.hash()
	if e.ID != hex.EncodeToString(digest[:]) {
		return false
	}
	pub, err := hex.DecodeString(e.PubKey)
	if err != nil {
		return false
	}
	key, err := schnorr.ParsePubKey(pub)
	if err != nil {
		return false
	}
	raw, err := hex.DecodeString(e.Sig)
	if err != nil {
		return false
	}
	signature, err := schnorr.ParseSignature(raw)
	return err == nil && signature.Verify(digest[:], key)
}

// exchange sends one message to a relay and hands every answer to done until
// it reports true.
func nostrExchange(ctx context.Context, relay string, message any, done func([]json.RawMessage) bool) error {
	ctx, cancel := context.WithTimeout(ctx, nostrRelayTimeout)
	defer cancel()
	conn, response, err := websocket.Dial(ctx, relay, &websocket.DialOptions{HTTPClient: httpClient})
	if response != nil && response.Body != nil {
		defer response.Body.Close()
	}
	if err != nil {
		return errors.New("relay is unreachable")
	}
	defer func() { _ = conn.CloseNow() }()
	conn.SetReadLimit(nostrRelayReadLimit)
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(message); err != nil {
		return err
	}
	if err := conn.Write(ctx, websocket.MessageText, bytes.TrimSpace(encoded.Bytes())); err != nil {
		return errors.New("relay closed the connection")
	}
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return errors.New("relay did not answer")
		}
		var parts []json.RawMessage
		if json.Unmarshal(data, &parts) == nil && len(parts) > 0 && done(parts) {
			return nil
		}
	}
}

func rawText(raw json.RawMessage) string {
	var text string
	_ = json.Unmarshal(raw, &text)
	return text
}

type nostrDelivery struct {
	accepted, answered int
	reason             string
}

// broadcast offers an event to every relay at once. One relay is enough for
// the note to exist, so the others may fail.
func (n *NostrAdapter) broadcast(ctx context.Context, event *nostrEvent) nostrDelivery {
	var (
		mu       sync.Mutex
		wait     sync.WaitGroup
		delivery nostrDelivery
	)
	for _, relay := range n.relays {
		wait.Go(func() {
			_ = nostrExchange(ctx, relay, []any{"EVENT", event}, func(parts []json.RawMessage) bool {
				if len(parts) < 3 || rawText(parts[0]) != "OK" || rawText(parts[1]) != event.ID {
					return false
				}
				var ok bool
				_ = json.Unmarshal(parts[2], &ok)
				mu.Lock()
				defer mu.Unlock()
				delivery.answered++
				if ok {
					delivery.accepted++
				} else if len(parts) > 3 {
					// "blocked: …", "rate-limited: …": the prefix is a fixed word.
					delivery.reason, _, _ = strings.Cut(rawText(parts[3]), ":")
				}
				return true
			})
		})
	}
	wait.Wait()
	return delivery
}

type nostrMetadata struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Picture     string `json:"picture"`
}

// GetProfile reads the newest profile the relays hold. A key without one is
// still a valid account, so it falls back to the short public key.
func (n *NostrAdapter) GetProfile(ctx context.Context, secret string) (*UserProfile, error) {
	key, err := nostrPrivateKey(secret)
	if err != nil {
		return nil, err
	}
	pubkey := nostrPublicKey(key)
	var (
		mu     sync.Mutex
		wait   sync.WaitGroup
		newest nostrEvent
	)
	for _, relay := range n.relays {
		wait.Go(func() {
			filter := map[string]any{"kinds": []int{nostrKindProfile}, "authors": []string{pubkey}, "limit": 1}
			_ = nostrExchange(ctx, relay, []any{"REQ", "profile", filter}, func(parts []json.RawMessage) bool {
				if rawText(parts[0]) != "EVENT" || len(parts) < 3 {
					return rawText(parts[0]) == "EOSE" || rawText(parts[0]) == "CLOSED"
				}
				var event nostrEvent
				if json.Unmarshal(parts[2], &event) != nil || event.Kind != nostrKindProfile || event.PubKey != pubkey || !event.valid() {
					return false
				}
				mu.Lock()
				defer mu.Unlock()
				if event.CreatedAt > newest.CreatedAt {
					newest = event
				}
				return false
			})
		})
	}
	wait.Wait()
	npub := encodeNIP19("npub", pubkey)
	var metadata nostrMetadata
	_ = json.Unmarshal([]byte(newest.Content), &metadata)
	short := npub[:12] + "…" + npub[len(npub)-4:]
	avatar := ""
	if strings.HasPrefix(metadata.Picture, "https://") {
		avatar = metadata.Picture
	}
	return &UserProfile{
		ID: pubkey, Username: textutil.FirstNonEmpty(metadata.Name, metadata.DisplayName, short),
		DisplayName: textutil.FirstNonEmpty(metadata.DisplayName, metadata.Name, short), AvatarURL: avatar,
	}, nil
}

func (n *NostrAdapter) RefreshAccountMetadata(ctx context.Context, secret string, _ AccountMetadataRequest) (*UserProfile, error) {
	return n.GetProfile(ctx, secret)
}

// UploadMedia stores a file on a public Blossom server, which takes files
// signed with the same key, and returns its address and type.
func (n *NostrAdapter) UploadMedia(ctx context.Context, secret, _ string, mimeType string, reader io.Reader) (string, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("reading Nostr media: %w", err)
	}
	digest := sha256.Sum256(data)
	hash := hex.EncodeToString(digest[:])
	now := time.Now().UTC()
	auth, err := signNostrEvent(secret, nostrKindBlossomAuth, [][]string{
		{"t", "upload"}, {"x", hash}, {"expiration", strconv.FormatInt(now.Add(10*time.Minute).Unix(), 10)},
	}, "Upload a picture", now)
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(auth)
	if err != nil {
		return "", err
	}
	body, err := DoRequest(ctx, http.MethodPut, n.mediaHost+"/upload", bytes.NewReader(data), map[string]string{
		headerAuthorization: "Nostr " + base64.StdEncoding.EncodeToString(encoded), headerContentType: mimeType, "User-Agent": credentialNetworkUserAgent,
	})
	if err != nil {
		return "", fmt.Errorf("nostr media upload: %w", err)
	}
	var blob struct {
		URL    string `json:"url"`
		SHA256 string `json:"sha256"`
	}
	if json.Unmarshal(body, &blob) != nil || !IsSafeContentURL(blob.URL) || (blob.SHA256 != "" && !strings.EqualFold(blob.SHA256, hash)) {
		return "", errors.New("nostr media upload returned no file")
	}
	return blob.URL, nil
}

// nostrNote is the note's text with its pictures' addresses, and the tags that
// describe the pictures and hashtags to other apps.
func nostrNote(req *PublishRequest) (string, [][]string) {
	content := ContentWithSettingURL(req.Content, req.Settings)
	tags := [][]string{}
	for index, address := range req.PlatformMediaIDs {
		content = strings.TrimSpace(content + "\n\n" + address)
		tag := []string{"imeta", "url " + address}
		if index < len(req.Media) && req.Media[index].MimeType != "" {
			tag = append(tag, "m "+req.Media[index].MimeType)
		}
		if index < len(req.MediaAltTexts) && strings.TrimSpace(req.MediaAltTexts[index]) != "" {
			tag = append(tag, "alt "+strings.TrimSpace(req.MediaAltTexts[index]))
		}
		tags = append(tags, tag)
	}
	for _, word := range strings.Fields(content) {
		name := strings.ToLower(strings.TrimRight(strings.TrimPrefix(word, "#"), ".,!?;:)"))
		if strings.HasPrefix(word, "#") && name != "" && !strings.Contains(name, "#") {
			tag := []string{"t", name}
			if !slices.ContainsFunc(tags, func(have []string) bool { return slices.Equal(have, tag) }) {
				tags = append(tags, tag)
			}
		}
	}
	return content, tags
}

func (n *NostrAdapter) Publish(ctx context.Context, secret, _ string, req *PublishRequest) (PublishResult, error) {
	content, tags := nostrNote(req)
	if content == "" || !utf8.ValidString(content) {
		return PublishResult{}, errors.New("a Nostr note needs text or a picture")
	}
	event, err := signNostrEvent(secret, nostrKindNote, tags, content, time.Now().UTC())
	if err != nil {
		return PublishResult{}, err
	}
	prepared := PublishResult{ProviderState: "nostr_note", ProviderReference: event.ID, RetrySafety: PublishRetryNever}
	if err := req.BeginWrite(prepared); err != nil {
		return PublishResult{}, err
	}
	delivery := n.broadcast(ctx, event)
	if delivery.accepted == 0 {
		if delivery.answered == len(n.relays) {
			prepared.SubmissionState = PublishSubmissionRejected
			return prepared, fmt.Errorf("every Nostr relay refused this note (%s)", textutil.FirstNonEmpty(delivery.reason, "no reason given"))
		}
		return prepared, errors.New("no Nostr relay confirmed this note")
	}
	result := AcceptedPublishResult(event.ID)
	result.ExternalURL = nostrNoteURL(event.ID)
	return result, req.Checkpoint(result)
}

func nostrNoteURL(eventID string) string {
	note := encodeNIP19("note", eventID)
	if note == "" {
		return ""
	}
	return "https://njump.me/" + note
}

// DeletePublishedPost asks the relays to drop a note. Nostr relays honour a
// signed request, but a copy elsewhere is out of anyone's reach.
func (n *NostrAdapter) DeletePublishedPost(ctx context.Context, secret, _ string, externalID string) error {
	id := strings.TrimSpace(externalID)
	if raw, err := hex.DecodeString(id); err != nil || len(raw) != 32 {
		return errors.New("nostr delete post: invalid note ID")
	}
	event, err := signNostrEvent(secret, nostrKindDelete, [][]string{{"e", id}, {"k", strconv.Itoa(nostrKindNote)}}, "", time.Now().UTC())
	if err != nil {
		return err
	}
	if n.broadcast(ctx, event).accepted == 0 {
		return errors.New("nostr delete post: no relay confirmed the request")
	}
	return nil
}

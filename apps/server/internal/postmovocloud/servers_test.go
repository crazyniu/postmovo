package postmovocloud_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api"
	"github.com/openpost/backend/internal/api/handlers"
	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/postmovocloud"
	"github.com/openpost/backend/internal/queue"
	"github.com/openpost/backend/internal/services/account_saver"
	"github.com/openpost/backend/internal/services/apitokens"
	"github.com/openpost/backend/internal/services/auth"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/entitlements"
	"github.com/openpost/backend/internal/services/mediaanalysis"
	"github.com/openpost/backend/internal/services/mediastore"
	"github.com/openpost/backend/internal/services/providerreadiness"
	"github.com/openpost/backend/internal/services/publications"
	"github.com/openpost/backend/internal/services/publisher"
	"github.com/openpost/backend/internal/services/tokenmanager"
	"github.com/openpost/backend/internal/services/videoprocessing"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/openpost/backend/internal/testdb"
)

const networkToken = "the-network's-own-token"

// post is what reached the network.
type post struct {
	token, account, text, replyTo string
	settings                      map[string]any
	mediaSettings                 []map[string]any
	files                         [][]byte
	cover                         []byte
	altTexts                      []string
}

// network is a social network with an adapter that takes files itself. The
// cloud's app is registered there.
type network struct {
	platform.Adapter
	scopes string

	mu      sync.Mutex
	posts   []post
	refuse  error
	revoked []string
	deleted []string
}

func (n *network) GenerateAuthURL(state string) (string, map[string]string) {
	return "https://network.example/authorize?" + url.Values{"state": {state}}.Encode(), nil
}

func (n *network) ExchangeCode(context.Context, string, map[string]string) (*platform.TokenResult, error) {
	return &platform.TokenResult{AccessToken: networkToken, Extra: map[string]string{"scope": n.scopes}}, nil
}

func (n *network) RefreshCapability() platform.RefreshCapability {
	return platform.RefreshCapability{CredentialSource: platform.RefreshCredentialNone}
}

func (n *network) GetProfile(context.Context, string) (*platform.UserProfile, error) {
	return &platform.UserProfile{ID: "blog-1", Username: "maker", CapabilityState: map[string]string{"account_kind": "blog"}}, nil
}

func (n *network) Publish(ctx context.Context, token, account string, req *platform.PublishRequest) (platform.PublishResult, error) {
	return n.PublishWithMedia(ctx, token, account, req, nil)
}

func (n *network) PublishWithMedia(ctx context.Context, token, account string, req *platform.PublishRequest, media []platform.UploadMediaRequest) (platform.PublishResult, error) {
	sent := post{token: token, account: account, text: req.Content, replyTo: req.ReplyToID, settings: req.Settings, mediaSettings: req.MediaSettings, altTexts: req.MediaAltTexts}
	for _, file := range media {
		content, err := io.ReadAll(file.Reader)
		if err != nil {
			return platform.PublishResult{}, err
		}
		sent.files = append(sent.files, content)
	}
	if cover, _ := req.Settings["cover_media_id"].(string); cover != "" {
		file, closer, err := req.OpenMedia(ctx, cover)
		if err != nil {
			return platform.PublishResult{}, err
		}
		defer closer.Close()
		if sent.cover, err = io.ReadAll(file.Reader); err != nil {
			return platform.PublishResult{}, err
		}
	}
	if err := req.BeginWrite(platform.PublishResult{ProviderState: "submitting", RetrySafety: platform.PublishRetryNever}); err != nil {
		return platform.PublishResult{}, err
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.refuse != nil {
		return platform.PublishResult{ProviderState: "submitting"}, n.refuse
	}
	n.posts = append(n.posts, sent)
	result := platform.AcceptedPublishResult("remote-" + uuid.NewString())
	result.ExternalURL = "https://network.example/" + result.ExternalID
	return result, nil
}

func (n *network) ListDestinationOptions(context.Context, string, platform.DestinationOptionsInput) (map[string][]platform.DestinationOption, error) {
	return map[string][]platform.DestinationOption{"blog": {{Value: "blog-1", Label: "Maker's blog"}}}, nil
}

// ResolveTaggedUsernames is what X charges for.
func (n *network) ResolveTaggedUsernames(_ context.Context, _ string, handles []string) (map[string]string, error) {
	found := map[string]string{}
	for _, handle := range handles {
		found[handle] = "42"
	}
	return found, nil
}

// limited is a network that says for each account what it allows.
type limited struct{ *network }

func (limited) AccountCapabilityKeyInput(platform.AccountCapabilityInput) string { return "" }

func (limited) ResolveAccountPublishingCapabilities(_ context.Context, token string, _ platform.AccountCapabilityInput) (platform.AccountCapabilityResult, error) {
	if token != networkToken {
		return platform.AccountCapabilityResult{}, errors.New("not signed in")
	}
	return platform.AccountCapabilityResult{
		PostingAs:         "Maker",
		Options:           map[string][]platform.DestinationOption{"tiktok_privacy_levels": {{Value: "PUBLIC_TO_EVERYONE", Label: "Everyone"}}, "googlebusiness_locations": {{Value: "blog-1", Label: "Shop"}}, "youtube_categories": {{Value: "22", Label: "People"}}},
		Constraints:       map[string]any{"max_video_duration_seconds": 600},
		AvailableFeatures: map[string]bool{"duet": true, "stitch": true, "comment": true},
	}, nil
}

func (n *network) DeletePublishedPost(_ context.Context, token, _, externalID string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.deleted = append(n.deleted, token+" "+externalID)
	return nil
}

func (n *network) RevokeAuthorization(_ context.Context, token string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.revoked = append(n.revoked, token)
	return nil
}

func (n *network) sent() []post {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]post(nil), n.posts...)
}

func (n *network) refuseWith(err error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.refuse = err
}

// server is a whole PostMovo: its API over HTTP, its queue and its database.
type server struct {
	t         *testing.T
	db        *bun.DB
	address   string
	user      string
	workspace string
	key       string
	crypto    *crypto.TokenEncryptor

	mu sync.Mutex
	// meddle may answer a request itself, or run the server and lose the answer.
	meddle func(w http.ResponseWriter, r *http.Request, serve http.Handler) bool
}

func startServer(t *testing.T, networks map[string]platform.Adapter, apps []platform.AppConfig) *server {
	t.Helper()
	s := &server{t: t, db: testdb.New(t), workspace: uuid.NewString(), crypto: crypto.NewTokenEncryptor("0123456789abcdef0123456789abcdef")}
	e := echo.New()
	web := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		meddle := s.meddle
		s.mu.Unlock()
		if meddle == nil || !meddle(w, r, e) {
			e.ServeHTTP(w, r)
		}
	}))
	s.address = "http://" + web.Listener.Addr().String()

	user := models.User{ID: uuid.NewString(), Email: uuid.NewString() + "@example.test", Username: uuid.NewString(), IsAdmin: true}
	organization := models.Organization{ID: uuid.NewString(), Name: "Maker"}
	for _, row := range []any{
		&user, &organization,
		&models.OrganizationMember{OrganizationID: organization.ID, UserID: user.ID, Role: "owner"},
		&models.Workspace{ID: s.workspace, OrganizationID: organization.ID, Name: "Maker"},
		&models.WorkspaceMember{WorkspaceID: s.workspace, UserID: user.ID, Role: models.WorkspaceRoleAdmin},
	} {
		_, err := s.db.NewInsert().Model(row).Exec(t.Context())
		require.NoError(t, err)
	}
	s.user = user.ID
	keys := apitokens.NewService(s.db)
	key, err := keys.GenerateToken(t.Context(), user.ID, "My server", apitokens.ScopeCLI, nil)
	require.NoError(t, err)
	s.key = key.Token

	catalog, err := providerreadiness.NewConfigurationCatalog(providerreadiness.OperatorRuntimeApps(apps, providerreadiness.ProviderEnvironmentDevelopment))
	require.NoError(t, err)
	readiness := providerreadiness.NewService(providerreadiness.NewRepository(s.db), providerreadiness.ServiceOptions{
		Configurations: catalog, DefaultControl: providerreadiness.RuntimeControlStateEnabled,
	})
	storage := mediastore.NewLocalStorage(t.TempDir(), s.address+"/media")
	tokens := tokenmanager.NewTokenManager(s.db, s.crypto)
	sender := publisher.NewService(s.db, tokens)
	sender.SetStorage(storage)
	sender.SetMediaStateEncryptor(s.crypto)
	sender.SetProviderReadiness(readiness)
	for name, adapter := range networks {
		tokens.SetProvider(name, adapter)
		sender.SetProvider(name, adapter)
	}
	people := auth.NewService("0123456789abcdef0123456789abcdef")
	authenticator := middleware.NewCompositeServiceWithSessions(people, keys, nil)
	video := videoprocessing.NewService(s.db, storage, mediaanalysis.FFmpegAnalyzer{})
	library := handlers.NewMediaHandler(s.db, storage, people, authenticator, nil)
	library.SetVideoProcessor(video)
	library.SetEntitlement(entitlements.NewSelfHostedService())
	library.RegisterLegacyRoutes(e)
	api.RegisterHumaRoutes(humaecho.NewV4WithGroup(e, e.Group("/api/v1"), api.OpenAPIConfig("1.0.0")), api.RouteDeps{
		DB: s.db, Authenticator: authenticator, APITokenService: keys, TokenEncryptor: s.crypto, TokenSource: tokens,
		MediaStorage: storage, MediaHandler: library,
		Entitlement: entitlements.NewSelfHostedService(), Providers: networks, ProviderReadinessService: readiness,
		FrontendURL: s.address, PublicURL: s.address,
	})
	web.Start()
	t.Cleanup(web.Close)

	worker := queue.NewWorker(s.db, uuid.NewString(), 20*time.Millisecond, queue.Services{Publisher: sender, Tokens: tokens, Storage: storage, Video: video})
	var others []string
	for _, job := range jobregistry.Definitions() {
		if job.Lane != jobregistry.LanePublish && job.Type != jobregistry.TypeMediaAnalyze {
			others = append(others, job.Type)
		}
	}
	worker.ExcludeJobTypes(others...)
	require.NoError(t, worker.ValidateExecutors())
	ctx, stop := context.WithCancel(context.WithoutCancel(t.Context()))
	done := make(chan struct{})
	go func() {
		defer close(done)
		worker.Start(ctx)
	}()
	t.Cleanup(func() {
		stop()
		<-done
	})
	return s
}

// interfere puts something between the server and whoever calls it.
func (s *server) interfere(meddle func(w http.ResponseWriter, r *http.Request, serve http.Handler) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.meddle = meddle
}

// ask sends a request with the server's own key. A nil answer expects success.
func (s *server) ask(method, path string, input, answer any) {
	s.t.Helper()
	page := s.browse(method, s.address+"/api/v1"+path, input, "Bearer "+s.key, nil)
	require.Less(s.t, page.status, 300, "%s %s: %s", method, path, page.body)
	if answer != nil {
		require.NoError(s.t, json.Unmarshal(page.body, answer), string(page.body))
	}
}

// page is what a browser step brings.
type page struct {
	status   int
	location string
	cookies  []*http.Cookie
	body     []byte
}

// browse sends a request without following redirects, as a browser step.
func (s *server) browse(method, address string, input any, authorization string, cookies []*http.Cookie) page {
	s.t.Helper()
	var body io.Reader
	if input != nil {
		encoded, err := json.Marshal(input)
		require.NoError(s.t, err)
		body = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(s.t.Context(), method, address, body)
	require.NoError(s.t, err)
	request.Header.Set("Content-Type", "application/json")
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(request)
	require.NoError(s.t, err)
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	require.NoError(s.t, err)
	return page{status: response.StatusCode, location: response.Header.Get("Location"), cookies: response.Cookies(), body: content}
}

// settled waits until a post is through and returns it. Waiting times between
// two tries or two looks pass at once.
func (s *server) settled(id string) publications.Publication {
	s.t.Helper()
	var current publications.Publication
	require.Eventually(s.t, func() bool {
		s.skipWaiting()
		current = s.post(id)
		return current.Status == models.PublicationStatusPublished || current.Status == models.PublicationStatusFailed && !current.Renditions[0].ErrorRetryable
	}, 20*time.Second, 50*time.Millisecond, "the post never settled")
	return current
}

func (s *server) post(id string) publications.Publication {
	s.t.Helper()
	var current publications.Publication
	s.ask(http.MethodGet, "/publications/"+id, nil, &current)
	return current
}

func (s *server) skipWaiting() {
	s.t.Helper()
	for _, statement := range []string{
		"UPDATE jobs SET run_at = now() WHERE status = 'pending' AND run_at > now()",
		"UPDATE provider_write_attempts SET reconcile_after = now() WHERE reconcile_after > now()",
	} {
		_, err := s.db.ExecContext(s.t.Context(), statement)
		require.NoError(s.t, err)
	}
}

// pair is PostMovo's cloud and a self-hosted server with a key to it.
type pair struct {
	*testing.T
	net    *network
	cloud  *server
	mine   *server
	client *postmovocloud.Cloud
}

func newPair(t *testing.T, name string) *pair {
	t.Helper()
	p := &pair{T: t, net: &network{scopes: map[string]string{
		"dribbble":       "public upload",
		"facebook":       "business_management pages_show_list pages_read_engagement pages_read_user_content pages_manage_engagement pages_manage_posts",
		"googlebusiness": "https://www.googleapis.com/auth/business.manage",
		"instagram":      "instagram_basic,instagram_content_publish",
		"kick":           "user:read chat:write moderation:chat_message:manage",
		"linkedin":       "openid profile w_member_social",
		"pinterest":      "boards:read boards:write pins:read pins:write user_accounts:read",
		"slack":          "chat:write,chat:write.public,channels:read,groups:read,files:write",
		"threads":        "threads_basic,threads_content_publish",
		"tumblr":         "basic write offline_access",
		"tiktok":         "user.info.basic,user.info.profile,user.info.stats,video.list,video.publish,video.upload",
		"youtube":        "https://www.googleapis.com/auth/youtube.readonly https://www.googleapis.com/auth/yt-analytics.readonly https://www.googleapis.com/auth/youtube.upload https://www.googleapis.com/auth/youtube.force-ssl",
		"twitch":         "user:write:chat moderator:manage:announcements moderator:manage:chat_messages",
		"x":              "tweet.read tweet.write users.read media.write like.write offline.access",
	}[name]}}
	var adapter platform.Adapter = p.net
	if name == "tiktok" || name == "youtube" || name == "googlebusiness" {
		adapter = limited{p.net}
	}
	p.cloud = startServer(t, map[string]platform.Adapter{name: adapter}, []platform.AppConfig{{Provider: name, ClientID: "postmovo", ClientSecret: "secret"}})
	var err error
	p.client, err = postmovocloud.New(p.cloud.address+"/api/v1", p.cloud.key)
	require.NoError(t, err)
	p.client.SetPauses(20*time.Millisecond, 100*time.Millisecond, 200*time.Millisecond, 500*time.Millisecond, time.Second, 2*time.Second)

	adapters := p.client.Adapters()
	networks := map[string]platform.Adapter{}
	apps := make([]platform.AppConfig, 0, len(adapters))
	for network, adapter := range adapters {
		networks[network], networks[network+":postmovo"] = adapter, adapter
		apps = append(apps, platform.AppConfig{Provider: network, ConnectionMode: platform.ConnectionModePostMovo, ClientID: "postmovo"})
	}
	p.mine = startServer(t, networks, apps)
	return p
}

// connect signs a channel in the way a person does and returns its ID here
// and in the cloud.
func (p *pair) connect(name string) (mine, cloud string) {
	p.Helper()
	back := p.signIn(name)
	require.Equal(p, "connected", back.Query().Get("status"), back.String())
	page := p.comeBack(back)
	require.Empty(p, page.Query().Get("oauth_status"), page.String())

	var account models.SocialAccount
	require.NoError(p, p.mine.db.NewSelect().Model(&account).Where("platform = ? AND is_active", name).Scan(p.Context()))
	return account.ID, back.Query().Get("account_ids")
}

// signIn goes through the cloud's page and returns the address it leads back to.
func (p *pair) signIn(name string) *url.URL {
	p.Helper()
	var start struct{ URL string }
	p.mine.ask(http.MethodGet, "/accounts/"+name+"/auth-url?workspace_id="+p.mine.workspace, nil, &start)
	signIn, err := url.Parse(start.URL)
	require.NoError(p, err)
	require.Equal(p, p.cloud.address, signIn.Scheme+"://"+signIn.Host, "the person signs in on PostMovo's page")
	link := p.cloud.address + "/api/v1" + signIn.Path

	started := p.cloud.browse(http.MethodPost, link+"/start", map[string]any{"platform": name}, "", nil)
	require.Equal(p, http.StatusOK, started.status, string(started.body))
	require.NoError(p, json.Unmarshal(started.body, &start))
	authorize, err := url.Parse(start.URL)
	require.NoError(p, err)
	callback := p.cloud.address + "/api/v1/accounts/" + name + "/callback?" + url.Values{"code": {"code"}, "state": {authorize.Query().Get("state")}}.Encode()
	called := p.cloud.browse(http.MethodGet, callback, nil, "", started.cookies)
	require.Equal(p, http.StatusTemporaryRedirect, called.status, string(called.body))
	var done struct {
		ReturnURL string `json:"return_url"`
	}
	require.NoError(p, json.Unmarshal(p.cloud.browse(http.MethodGet, link, nil, "", started.cookies).body, &done))
	back, err := url.Parse(done.ReturnURL)
	require.NoError(p, err)
	require.Equal(p, p.mine.address, back.Scheme+"://"+back.Host)
	return back
}

// hold stores a signed-in channel without going through a sign-in page.
func (s *server) hold(name, token, scopes string, state map[string]string) string {
	s.t.Helper()
	saved, err := account_saver.NewAccountSaver(s.db, s.crypto).SaveAccountFromInput(s.t.Context(), account_saver.SaveAccountInput{
		Actor: workspaceaccess.ActorFacts{UserID: s.user}, UserID: s.user, WorkspaceID: s.workspace,
		PlatformName: name, AccountID: "blog-1", AccountUsername: "maker", CapabilityState: state,
		Token: &platform.TokenResult{AccessToken: token, Extra: map[string]string{"scope": scopes}},
	})
	require.NoError(s.t, err)
	return saved.ID
}

// comeBack opens the address the cloud's page led to in the browser that is
// signed in here, and returns the page that shows.
func (p *pair) comeBack(address *url.URL) *url.URL {
	p.Helper()
	returned := p.mine.browse(http.MethodGet, address.String(), nil, "Bearer "+p.mine.key, nil)
	require.Equal(p, http.StatusTemporaryRedirect, returned.status, string(returned.body))
	shown, err := url.Parse(returned.location)
	require.NoError(p, err)
	return shown
}

func picture(t *testing.T, shade uint8) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 400, 300))
	img.Set(1, 1, color.RGBA{R: shade, A: 255})
	var file bytes.Buffer
	require.NoError(t, png.Encode(&file, img))
	return file.Bytes()
}

// film is four seconds of an upright video.
func film(t *testing.T) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), "film.mp4")
	output, err := exec.CommandContext(t.Context(), "ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=c=blue:s=540x960:r=25", "-t", "4", "-c:v", "libx264", "-pix_fmt", "yuv420p", path).CombinedOutput()
	require.NoError(t, err, string(output))
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	return content
}

// upload puts a file into the server's media library.
func (s *server) upload(filename, mimeType string, content []byte) string {
	s.t.Helper()
	var session struct {
		MediaID string `json:"media_id"`
		Upload  struct {
			Method string `json:"method"`
			URL    string `json:"url"`
		} `json:"upload"`
	}
	s.ask(http.MethodPost, "/media/upload-session", map[string]any{
		"workspace_id": s.workspace, "filename": filename, "mime_type": mimeType, "size": len(content),
	}, &session)
	target, err := url.Parse(s.address)
	require.NoError(s.t, err)
	target, err = target.Parse(session.Upload.URL)
	require.NoError(s.t, err)
	request, err := http.NewRequestWithContext(s.t.Context(), session.Upload.Method, target.String(), bytes.NewReader(content))
	require.NoError(s.t, err)
	request.Header.Set("Authorization", "Bearer "+s.key)
	request.Header.Set("Content-Type", mimeType)
	response, err := http.DefaultClient.Do(request)
	require.NoError(s.t, err)
	defer response.Body.Close()
	require.Less(s.t, response.StatusCode, 300)
	var file struct {
		ID             string `json:"id"`
		AnalysisStatus string `json:"analysis_status"`
	}
	require.Eventually(s.t, func() bool {
		s.ask(http.MethodPost, "/media/upload-session/"+session.MediaID+"/complete", map[string]any{"workspace_id": s.workspace}, &file)
		return file.AnalysisStatus == mediaanalysis.AnalysisStatusReady
	}, 20*time.Second, 50*time.Millisecond)
	return file.ID
}

// publish writes a post for the channel and sends it now.
func (s *server) publish(draft map[string]any) string {
	s.t.Helper()
	draft["workspace_id"], draft["title"] = s.workspace, ""
	var saved publications.Publication
	s.ask(http.MethodPost, "/publications", draft, &saved)
	s.ask(http.MethodPost, "/publications/"+saved.ID+"/publish-now", map[string]any{"expected_revision": saved.Revision}, nil)
	return saved.ID
}

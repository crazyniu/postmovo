package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/testdb"
)

func TestDeletingAPublishedPostFromItsNetworkQueuesOneDelete(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	ctx := t.Context()
	now := time.Now().UTC()
	seedHandlerWorkspace(t, db)
	seedHandlerUsers(t, db, "user-1")
	_, err := db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "workspace-1", UserID: "user-1", Role: models.WorkspaceRoleEditor}).Exec(ctx)
	require.NoError(t, err)
	seedHandlerAccount(t, db, "account-fb", "facebook")
	seedHandlerAccount(t, db, "account-tt", "tiktok")
	publication := &models.Publication{
		ID: "publication-1", WorkspaceID: "workspace-1", CreatedByID: "user-1", Title: "Launch",
		ContentProfile: models.ContentProfileShortText, SourceText: "Launch", SourceContent: "Launch",
		Status: models.PublicationStatusPublished, MetadataJSON: "{}", ReleasePlanJSON: "{}", CreatedAt: now, UpdatedAt: now,
	}
	_, err = db.NewInsert().Model(publication).Exec(ctx)
	require.NoError(t, err)
	for _, rendition := range []models.Rendition{
		{ID: "rendition-fb", PublicationID: publication.ID, SocialAccountID: "account-fb", TargetKey: "facebook", Platform: "facebook", Profile: models.ContentProfileShortText, Body: "Launch", SettingsJSON: "{}", Status: models.RenditionStatusPublished, ExternalID: "page_1", CreatedAt: now, UpdatedAt: now},
		{ID: "rendition-tt", PublicationID: publication.ID, SocialAccountID: "account-tt", TargetKey: "tiktok", Platform: "tiktok", Profile: models.ContentProfileShortText, Body: "Launch", SettingsJSON: "{}", Status: models.RenditionStatusPublished, ExternalID: "tt_1", CreatedAt: now, UpdatedAt: now},
	} {
		_, err = db.NewInsert().Model(&rendition).Exec(ctx)
		require.NoError(t, err)
	}
	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	handler := NewPublicationHandler(db, testAuthenticator{}, nil)
	handler.RegisterNetworkDeletionRoutes(api)
	post := func(account string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/publications/publication-1/renditions/"+account+"/network-deletion", nil)
		req.Header.Set("Authorization", "Bearer web-token")
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		return rec
	}

	rec := post("account-fb")
	require.Equal(t, http.StatusAccepted, rec.Code, rec.Body.String())
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Equal(t, "deleting", body["state"])
	require.Equal(t, true, body["supported"])
	require.Equal(t, http.StatusAccepted, post("account-fb").Code)
	jobs, err := db.NewSelect().Model((*models.Job)(nil)).Where("type = ?", jobregistry.TypePostmovoPostDelete).Count(ctx)
	require.NoError(t, err)
	require.EqualValues(t, 1, jobs, "asking twice queues one delete")

	rec = post("account-tt")
	require.Equal(t, http.StatusConflict, rec.Code)
	require.Contains(t, rec.Body.String(), "TikTok doesn't let apps delete posts.")

	responses, err := handler.loadPublicationResponses(ctx, []models.Publication{*publication})
	require.NoError(t, err)
	require.Len(t, responses, 1)
	byAccount := map[string]*RenditionResponse{}
	for i := range responses[0].Renditions {
		byAccount[responses[0].Renditions[i].SocialAccountID] = &responses[0].Renditions[i]
	}
	require.Len(t, byAccount, 2)
	require.NotNil(t, byAccount["account-fb"].NetworkDeletion)
	require.Equal(t, "deleting", byAccount["account-fb"].NetworkDeletion.State)
	require.NotNil(t, byAccount["account-tt"].NetworkDeletion)
	require.False(t, byAccount["account-tt"].NetworkDeletion.Supported)
	require.Equal(t, "TikTok doesn't let apps delete posts. Delete it in the TikTok app.", byAccount["account-tt"].NetworkDeletion.UnsupportedReason)
}

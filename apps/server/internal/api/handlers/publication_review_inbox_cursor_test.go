package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/openpost/backend/internal/models"
	"github.com/stretchr/testify/require"
)

func TestAssignedReviewInboxExposesLaterPage(t *testing.T) {
	f := newReviewInboxFixture(t)
	ctx := t.Context()
	original := f.createPost(t, "Existing review")
	asked := f.sendReview(t, original.ID, "client-1")
	var publication models.Publication
	var review models.PublicationReview
	require.NoError(t, f.srv.db.NewSelect().Model(&publication).Where("id = ?", original.ID).Scan(ctx))
	require.NoError(t, f.srv.db.NewSelect().Model(&review).Where("id = ?", asked.ID).Scan(ctx))
	publications, reviews := make([]models.Publication, reviewInboxLimit+5), make([]models.PublicationReview, reviewInboxLimit+5)
	for i := range publications {
		publications[i], reviews[i] = publication, review
		publications[i].ID, reviews[i].ID = fmt.Sprintf("audit-post-%03d", i), fmt.Sprintf("audit-review-%03d", i)
		publications[i].ReviewID, reviews[i].PublicationID = "", publications[i].ID
	}
	_, err := f.srv.db.NewInsert().Model(&publications).Exec(ctx)
	require.NoError(t, err)
	_, err = f.srv.db.NewInsert().Model(&reviews).Exec(ctx)
	require.NoError(t, err)
	_, err = f.srv.db.NewRaw("UPDATE publications SET review_id=replace(id,'audit-post-','audit-review-') WHERE id LIKE 'audit-post-%'").Exec(ctx)
	require.NoError(t, err)
	get := func(path string) map[string]any {
		response := publicationApplicationRequest(ctx, t, f.client, http.MethodGet, path, nil)
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		var body map[string]any
		require.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
		return body
	}
	first := get("/api/v1/publication-reviews?workspace_id=ws-1")
	require.Equal(t, true, first["has_more"])
	require.Len(t, first["items"], reviewInboxLimit)
	t.Logf("first page items=%d, has_more=%v, next_cursor=%v", len(first["items"].([]any)), first["has_more"], first["next_cursor"])
	cursor, ok := first["next_cursor"].(string)
	require.True(t, ok && cursor != "", "there must be a stable continuation for the advertised remaining reviews")
	var anchor models.PublicationReview
	require.NoError(t, f.srv.db.NewSelect().Model(&anchor).Where("id = ?", cursor).Scan(ctx))
	// Deciding the last item from the old page does not invalidate its cursor.
	_, err = f.srv.db.NewUpdate().Model((*models.PublicationReview)(nil)).Set("decision = ?", "approved").Where("id = ?", cursor).Exec(ctx)
	require.NoError(t, err)
	second := get("/api/v1/publication-reviews?workspace_id=ws-1&cursor=" + cursor)
	require.Len(t, second["items"], 6)
	require.Equal(t, false, second["has_more"])
	require.NotContains(t, second, "next_cursor")
	ids := map[string]bool{}
	for _, item := range first["items"].([]any) {
		ids[item.(map[string]any)["id"].(string)] = true
	}
	for _, item := range second["items"].([]any) {
		require.False(t, ids[item.(map[string]any)["id"].(string)], "no duplicate review across pages")
	}

	// A review owned by another reviewer is not a valid cursor.
	other := f.sendReview(t, f.createPost(t, "another client's review").ID, "client-2")
	response := publicationApplicationRequest(ctx, t, f.client, http.MethodGet, "/api/v1/publication-reviews?workspace_id=ws-1&cursor="+other.ID, nil)
	require.Equal(t, http.StatusBadRequest, response.Code, response.Body.String())
	response = publicationApplicationRequest(ctx, t, f.otherClient, http.MethodGet, "/api/v1/publication-reviews?workspace_id=ws-1&cursor="+cursor, nil)
	require.Equal(t, http.StatusBadRequest, response.Code, response.Body.String())
	// Same reviewer, different workspace is not a valid anchor either.
	foreignPost := publication
	foreignPost.ID, foreignPost.WorkspaceID, foreignPost.ReviewID = "other-workspace-post", "ws-2", ""
	_, err = f.srv.db.NewInsert().Model(&foreignPost).Exec(ctx)
	require.NoError(t, err)
	foreign := review
	foreign.ID, foreign.WorkspaceID, foreign.PublicationID = "other-workspace-review", "ws-2", foreignPost.ID
	_, err = f.srv.db.NewInsert().Model(&foreign).Exec(ctx)
	require.NoError(t, err)
	response = publicationApplicationRequest(ctx, t, f.client, http.MethodGet, "/api/v1/publication-reviews?workspace_id=ws-1&cursor="+foreign.ID, nil)
	require.Equal(t, http.StatusBadRequest, response.Code, response.Body.String())
	response = publicationApplicationRequest(ctx, t, f.client, http.MethodGet, "/api/v1/publication-reviews?workspace_id=ws-1&cursor=missing", nil)
	require.Equal(t, http.StatusBadRequest, response.Code, response.Body.String())
}

package handlers

// PostMovo fork: Buffer's "Delete from <network>". A published destination
// can be deleted from its network; the post stays in Sent, marked deleted.

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/services/postmovopostdelete"
	publicationservice "github.com/openpost/backend/internal/services/publications"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

type NetworkDeletionInput struct {
	PathID    string `path:"id" doc:"Publication ID"`
	AccountID string `path:"account_id" doc:"Destination account ID"`
}

type NetworkDeletionOutput struct {
	Body publicationservice.NetworkDeletionResponse
}

// RegisterNetworkDeletionRoutes adds deleting a published destination from
// its network.
func (h *PublicationHandler) RegisterNetworkDeletionRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID:   "delete-publication-rendition-from-network",
		Method:        http.MethodPost,
		Path:          "/publications/{id}/renditions/{account_id}/network-deletion",
		Summary:       "Delete a published post from its network",
		Description:   "Queues deleting one published destination from its network. The post stays in PostMovo, marked deleted. Asking again while a delete runs, or after it finished, returns the existing deletion.",
		Tags:          []string{tagPublications},
		Middlewares:   huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		DefaultStatus: http.StatusAccepted,
		Errors:        []int{403, 404, 409},
	}, h.deleteFromNetwork)
}

func (h *PublicationHandler) deleteFromNetwork(ctx context.Context, input *NetworkDeletionInput) (*NetworkDeletionOutput, error) {
	if err := h.requireExternalPublicationAccounts(ctx, input.PathID); err != nil {
		return nil, err
	}
	userID := middleware.GetUserID(ctx)
	// Published posts are not editable, so authorize Edit on the
	// Workspace without the editable-status check.
	publication, err := h.loadPublication(ctx, input.PathID, userID)
	if err != nil {
		return nil, err
	}
	if err := requireWorkspaceLevel(ctx, h.db, publication.WorkspaceID, userID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	if err := h.requirePersonToDeleteFromYouTube(ctx, publication.ID, input.AccountID); err != nil {
		return nil, err
	}
	deletion, err := postmovopostdelete.New(h.db, nil).Request(ctx, publication.WorkspaceID, publication.ID, input.AccountID, userID)
	var unsupported *postmovopostdelete.UnsupportedError
	var reconnect *postmovopostdelete.ReconnectError
	switch {
	case errors.Is(err, postmovopostdelete.ErrNotFound):
		return nil, huma.Error404NotFound("publication destination not found")
	case errors.Is(err, postmovopostdelete.ErrNotPublished):
		return nil, huma.Error409Conflict("Only published posts can be deleted from their network.")
	case errors.As(err, &unsupported):
		return nil, huma.Error409Conflict(unsupported.Reason)
	case errors.As(err, &reconnect):
		return nil, huma.Error409Conflict(reconnect.Error(), &huma.ErrorDetail{Location: "reconnect_required"})
	case err != nil:
		return nil, huma.Error500InternalServerError("failed to delete the post from its network")
	}
	views, err := postmovopostdelete.LoadViews(ctx, h.db, []string{publication.ID})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load the deletion")
	}
	out := &NetworkDeletionOutput{}
	if response := networkDeletionResponse(views, deletion.RenditionID); response != nil {
		out.Body = *response
	}
	return out, nil
}

// attachPostMovoState adds what the web app shows beside a destination's
// result: a YouTube video that waits for a person, and deletion on the network.
func attachPostMovoState(ctx context.Context, db bun.IDB, responses []PublicationResponse) ([]PublicationResponse, error) {
	if err := attachAwaitingApproval(ctx, db, responses); err != nil {
		return nil, err
	}
	return attachNetworkDeletions(ctx, db, responses)
}

// attachNetworkDeletions adds the deletion view to published destinations.
func attachNetworkDeletions(ctx context.Context, db bun.IDB, responses []PublicationResponse) ([]PublicationResponse, error) {
	ids := make([]string, 0, len(responses))
	for _, response := range responses {
		for _, rendition := range response.Renditions {
			if rendition.Status == "published" {
				ids = append(ids, response.ID)
				break
			}
		}
	}
	if len(ids) == 0 {
		return responses, nil
	}
	views, err := postmovopostdelete.LoadViews(ctx, db, ids)
	if err != nil {
		return nil, err
	}
	for i := range responses {
		for j := range responses[i].Renditions {
			responses[i].Renditions[j].NetworkDeletion = networkDeletionResponse(views, responses[i].Renditions[j].ID)
		}
	}
	return responses, nil
}

func networkDeletionResponse(views map[string]postmovopostdelete.View, renditionID string) *publicationservice.NetworkDeletionResponse {
	view, ok := views[renditionID]
	if !ok {
		return nil
	}
	response := &publicationservice.NetworkDeletionResponse{
		Supported: view.Support.Supported, UnsupportedReason: view.Support.Reason,
		ReconnectRequired: view.Support.ReconnectRequired,
		State:             view.State, ErrorCode: view.ErrorCode, ErrorMessage: view.ErrorMessage,
	}
	if !view.At.IsZero() {
		response.At = view.At.UTC().Format(time.RFC3339)
	}
	return response
}

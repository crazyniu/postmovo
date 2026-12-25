package handlers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

const pinterestWriteScope = "boards:write"

type CreatePublishingOptionInput struct {
	AccountID string `path:"account_id" doc:"Connected social account ID"`
	Source    string `path:"source" doc:"Collection to add to: pinterest_boards or pinterest_sections"`
	Body      struct {
		Name        string `json:"name" minLength:"1" maxLength:"180"`
		Description string `json:"description,omitempty" maxLength:"500" doc:"Only for a board"`
		Secret      bool   `json:"secret,omitempty" doc:"Only for a board: show it to nobody else"`
		Context     string `json:"context,omitempty" doc:"The board a new section belongs to"`
	}
}

type CreatePublishingOptionOutput struct {
	Body platform.DestinationOption
}

func (h *DestinationOptionsHandler) registerCreatePublishingOption(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "create-account-publishing-option",
		Method:      http.MethodPost,
		Path:        "/accounts/{account_id}/publishing-options/{source}",
		Summary:     "Create a board or section on the network",
		Description: "Adds a Pinterest board, or a section of one, to the connected account at once, and returns the value to put in a post's settings. Read the collection again before you repeat a request that got no answer.",
		Tags:        []string{tagAccounts},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 403, 404, 502},
	}, h.createPublishingOption)
}

func (h *DestinationOptionsHandler) createPublishingOption(ctx context.Context, input *CreatePublishingOptionInput) (*CreatePublishingOptionOutput, error) {
	account, err := h.loadDestinationAccount(ctx, input.AccountID)
	if err != nil {
		return nil, err
	}
	if err := requireWorkspaceLevel(ctx, h.db, account.WorkspaceID, middleware.GetUserID(ctx), workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	if err := requireExternalAccountGrants(ctx, h.db, account.WorkspaceID, []string{account.ID}); err != nil {
		return nil, err
	}
	creator, ok := h.adapterForDestinationAccount(account).(platform.PublishingOptionCreator)
	if !ok {
		return nil, huma.Error400BadRequest("PostMovo can create boards and sections on Pinterest only")
	}
	if account.Platform == capabilities.ProviderPinterest && !accountHasGrantedScope(account, pinterestWriteScope) {
		return nil, huma.Error403Forbidden("Reconnect this Pinterest account to allow PostMovo to create boards")
	}
	option, err := platform.NewPublishingOption{
		Source: input.Source, Name: input.Body.Name, Description: input.Body.Description, Secret: input.Body.Secret, Context: input.Body.Context,
	}.Check()
	if err != nil {
		return nil, huma.Error400BadRequest(strings.TrimPrefix(err.Error(), platform.ErrOptionInput.Error()+": "))
	}
	if h.tokenSource == nil {
		return nil, huma.Error502BadGateway("provider access token service is unavailable")
	}
	accessToken, err := h.tokenSource.GetValidAccessToken(ctx, account.ID)
	if err != nil {
		return nil, huma.Error502BadGateway("failed to authorize the network")
	}
	created, err := creator.CreatePublishingOption(ctx, accessToken, option)
	if err == nil {
		return &CreatePublishingOptionOutput{Body: created}, nil
	}
	log.Printf("failed to create publishing option account=%s provider=%s source=%s: %v", account.ID, account.Platform, input.Source, err)
	var refused *platform.HTTPError
	if errors.As(err, &refused) && refused.StatusCode >= 400 && refused.StatusCode < 500 && refused.StatusCode != http.StatusRequestTimeout {
		return nil, huma.Error400BadRequest(fmt.Sprintf("The network refused the new value (status %d). Check that the name is not used yet.", refused.StatusCode))
	}
	return nil, huma.Error502BadGateway("The network did not confirm the new value. Read the list before you try again")
}

package handlers

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/services/mediastore"
)

const (
	mcpToolCreateUpload   = "create_media_upload"
	mcpToolCompleteUpload = "complete_media_upload"
)

type mcpUploadRequest struct {
	Method    string            `json:"method"`
	URL       string            `json:"url"`
	Headers   map[string]string `json:"headers" doc:"Headers to send with the file"`
	ExpiresAt string            `json:"expires_at"`
}

type mcpUploadPlan struct {
	MediaID  string           `json:"media_id,omitempty" doc:"ID to pass to complete_media_upload"`
	Upload   mcpUploadRequest `json:"upload"`
	Complete bool             `json:"complete" doc:"Whether complete_media_upload must follow. When false, the upload's own answer holds the media ID"`
}

type mcpUploadCompleted struct {
	Status string            `json:"status" enum:"stored,verifying" doc:"stored: attach it now. verifying: call again in a few seconds"`
	Media  MediaUploadResult `json:"media"`
}

func mcpUploadTools() []mcpPostMovoTool {
	return []mcpPostMovoTool{
		{
			name: mcpToolCreateUpload, title: "Create media upload", mode: mcpOperationExecute,
			description: "Prepare the upload of a local file, up to 5 GB, for a client that can send HTTP requests itself, for example curl in a shell. Returns one request: send the file's bytes with upload.method to upload.url with upload.headers (curl --upload-file), then call complete_media_upload. A client without a shell uses upload_media_from_url, or gives the person the media library from get_dashboard_link and finds the file with list_media afterwards.",
			status:      mcpToolStatus{Invoking: "Preparing upload", Invoked: "Upload ready"},
			properties: map[string]any{
				"filename":  mcpTextProperty("File name with its extension, such as launch.mp4."),
				"size":      map[string]any{"type": "integer", "minimum": 1, "description": "Exact file size in bytes. The upload is refused when it differs."},
				"mime_type": mcpTextProperty("MIME type, such as video/mp4."),
				"alt_text":  mcpTextProperty("Description of an image for people who cannot see it."),
			},
			required: []string{"filename", "size", "mime_type"},
			output:   mcpAuthoringSchema[mcpUploadPlan],
			run:      (*MCPHandler).createMCPMediaUpload,
		},
		{
			name: mcpToolCompleteUpload, title: "Complete media upload", mode: mcpOperationExecute,
			description: "Check and save a file sent with create_media_upload. Returns the media; use its id in create_post once status is stored. A large file answers verifying first.",
			status:      mcpToolStatus{Invoking: "Checking upload", Invoked: "Upload checked"},
			properties:  map[string]any{"media_id": mcpTextProperty("media_id returned by create_media_upload.")},
			required:    []string{"media_id"},
			output:      mcpAuthoringSchema[mcpUploadCompleted],
			run:         (*MCPHandler).completeMCPMediaUpload,
		},
	}
}

func (h *MCPHandler) createMCPMediaUpload(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		Filename    string `json:"filename"`
		Size        int64  `json:"size"`
		MimeType    string `json:"mime_type"`
		AltText     string `json:"alt_text"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if h.mediaHandler == nil {
		return nil, "", errMCPUploadsUnavailable()
	}
	if _, direct := h.mediaHandler.storage.(mediastore.DirectUploadStorage); !direct {
		return h.createMCPServerUpload(ctx, args)
	}
	if input.Size > MaxDirectMediaUploadBytes {
		return nil, "", huma.Error400BadRequest("The file is larger than 5 GB. Upload it in the PostMovo media library instead.")
	}
	request := &CreateMediaUploadSessionInput{}
	request.Body.WorkspaceID, request.Body.Filename, request.Body.Size = input.WorkspaceID, input.Filename, input.Size
	request.Body.MimeType, request.Body.AltText = input.MimeType, input.AltText
	out, err := h.mediaHandler.createMediaUploadSession(ctx, request)
	if err != nil {
		return nil, "", err
	}
	target := out.Body.Upload
	// Every HTTP client sends the length itself; a second one breaks the request.
	delete(target.Headers, "Content-Length")
	return mcpUploadPlan{MediaID: out.Body.MediaID, Complete: true, Upload: mcpUploadRequest{
		Method: target.Method, URL: target.URL, Headers: target.Headers, ExpiresAt: target.ExpiresAt,
	}}, "Send the file with upload, then call complete_media_upload.", nil
}

// createMCPServerUpload sends the file through PostMovo's own upload address,
// for an instance that keeps media on its disk.
func (h *MCPHandler) createMCPServerUpload(ctx context.Context, args map[string]any) (any, string, error) {
	result, rpcErr := h.createLocalMediaUploadTicket(ctx, middleware.GetUserID(ctx), args)
	if rpcErr != nil {
		return nil, "", huma.NewError(http.StatusBadRequest, rpcErr.Message)
	}
	ticket, _ := result.(map[string]any)
	meta, _ := ticket["_meta"].(map[string]any)
	upload, _ := meta["upload"].(map[string]any)
	headers, _ := upload["headers"].(map[string]string)
	address, _ := upload["url"].(string)
	expiresAt, _ := upload["expires_at"].(string)
	if address == "" {
		return nil, "", errMCPUploadsUnavailable()
	}
	return mcpUploadPlan{Upload: mcpUploadRequest{
		Method: http.MethodPut, URL: address, Headers: headers, ExpiresAt: expiresAt,
	}}, "Send the file with upload; its answer holds the media ID.", nil
}

func (h *MCPHandler) completeMCPMediaUpload(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		MediaID     string `json:"media_id"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if h.mediaHandler == nil {
		return nil, "", errMCPUploadsUnavailable()
	}
	request := &CompleteMediaUploadSessionInput{PathID: input.MediaID}
	request.Body.WorkspaceID, request.Body.AcceptPending = input.WorkspaceID, true
	out, err := h.mediaHandler.completeMediaUploadSession(ctx, request)
	if err != nil {
		return nil, "", err
	}
	if out.Status == http.StatusAccepted {
		return mcpUploadCompleted{Status: "verifying", Media: out.Body}, "PostMovo is still checking the file. Call complete_media_upload again in a few seconds.", nil
	}
	return mcpUploadCompleted{Status: "stored", Media: out.Body}, "File stored: " + out.Body.ID, nil
}

func errMCPUploadsUnavailable() error {
	return huma.Error503ServiceUnavailable("Media uploads are unavailable.")
}

package publications

// NetworkDeletionResponse describes deleting a published post from its
// network (PostMovo fork).
type NetworkDeletionResponse struct {
	Supported         bool   `json:"supported" doc:"PostMovo can delete posts on this network and connection"`
	UnsupportedReason string `json:"unsupported_reason,omitempty" doc:"Why the post can't be deleted from PostMovo, when it can't"`
	ReconnectRequired bool   `json:"reconnect_required" doc:"The connection must be reconnected to grant the delete permission"`
	State             string `json:"state,omitempty" enum:"deleting,deleted,failed,gone" doc:"deleting or deleted through PostMovo, failed with the error below, or gone: no longer on the network without PostMovo deleting it"`
	At                string `json:"at,omitempty" doc:"When the post was deleted, the delete last changed, or PostMovo noticed it was gone"`
	ErrorCode         string `json:"error_code,omitempty" doc:"Failure code; reconnect_required when reconnecting fixes it"`
	ErrorMessage      string `json:"error_message,omitempty" doc:"Failure message for people"`
}

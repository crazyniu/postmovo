package handlers

import "net/url"

// PostMovo: what an AI app does on YouTube waits for the user (package
// youtubepolicy). Its answers say so and link to where the user approves it.

const (
	mcpYouTubeInstructions = " YouTube works like the other networks, except that the user approves every video and every comment reply in PostMovo before it goes out. An answer with awaiting_approval names the link: show it to the user."
	mcpYouTubeVideoRule    = " A YouTube video goes out once the user has approved it in PostMovo."
	mcpYouTubeReplyRule    = " A YouTube reply goes out once the user sends it in PostMovo."
)

// inApp ends a sentence with where the user does it in the web app, if the
// server knows its own address.
func (h *MCPHandler) inApp(sentence, path string) string {
	if h.publicURL == "" {
		return sentence + "."
	}
	return sentence + ": " + h.publicURL + path
}

// withVideoApproval completes the answer about a post whose YouTube video
// waits for the user.
func (h *MCPHandler) withVideoApproval(message string, status *mcpPublicationStatus) string {
	if !status.AwaitingApproval {
		return message
	}
	path := "/publications?publication=" + url.QueryEscape(status.ID)
	if h.publicURL != "" {
		status.ApprovalURL = h.publicURL + path
	}
	return h.inApp(message+". The YouTube video waits until the user approves it in PostMovo", path)
}

// replyWaits is the answer about a YouTube reply that the user sends
// themselves. itemID is the comment in Community, if it is known.
func (h *MCPHandler) replyWaits(itemID string) string {
	path := "/community"
	if itemID != "" {
		path += "?item=" + url.QueryEscape(itemID)
	}
	return h.inApp("The YouTube reply waits under its comment until the user sends it in PostMovo", path)
}

// mcpCommentResult answers a comment action. Without a job, the reply waits
// for the user.
func (h *MCPHandler) mcpCommentResult(message, jobID string) map[string]any {
	result := map[string]any{"message": message, "job_id": jobID}
	if jobID == "" {
		message = h.replyWaits("")
		result["message"], result["awaiting_approval"] = message, true
	}
	return map[string]any{"content": []mcpContent{{Type: "text", Text: message}}, "structuredContent": result}
}

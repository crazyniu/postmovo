package models

// PostMovo: a file that was deleted after its owner's plan ended, while a draft
// or a planned post still names it. The media row stays, without the file.
const (
	// MediaFileDeleted is the analysis status of such a file.
	MediaFileDeleted = "deleted"
	// MediaFileDeletedMessage says it to whoever wants to use the file.
	MediaFileDeletedMessage = "This file was deleted 90 days after your plan ended. Choose another one."
)

// FileDeleted reports a media row without its file.
func (m *MediaAttachment) FileDeleted() bool { return m.AnalysisStatus == MediaFileDeleted }

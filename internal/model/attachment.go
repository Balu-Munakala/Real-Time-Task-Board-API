package model

import (
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/base"
	"github.com/google/uuid"
)

type Attachment struct {
	base.Base
	IssueId     uuid.UUID  `json:"issue_id" db:"issue_id"`
	CommentId   *uuid.UUID `json:"comment_id" db:"comment_id"`
	Filename    string     `json:"filename" db:"filename"`
	MimeType    string     `json:"mime_type" db:"mime_type"`
	FileSize    int64      `json:"file_size" db:"file_size"`
	FileContent []byte     `json:"file_content" db:"file_content"`
	UploadedBy  uuid.UUID  `json:"uploaded_by" db:"uploaded_by"`
}

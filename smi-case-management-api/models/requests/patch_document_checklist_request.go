package requests

import "time"

type PatchDocumentChecklist struct {
	IsMarked   *bool      `json:"isMarked,omitempty" example:"true"`
	MarkedDate *time.Time `json:"markedDate,omitempty" example:"2023-01-01T00:00:00.000Z"`
	MarkedBy   *string    `json:"markedBy,omitempty" example:"wensky"`
}

func NewPatchDocumentChecklist() *PatchDocumentChecklist {
	return &PatchDocumentChecklist{
		IsMarked:   nil,
		MarkedDate: nil,
		MarkedBy:   nil,
	}
}

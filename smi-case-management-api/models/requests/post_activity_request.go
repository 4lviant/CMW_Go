package requests

import "time"

type PostActivity struct {
	CaseId             int        `json:"caseID" example:"52483"`
	ActivityProcess    string     `json:"activityProcess" example:"Pre-Admission"`
	ActivityCategoryId int        `json:"activityCategoryID" example:"1"`
	ActivitySubjectId  int        `json:"activitySubjectID" example:"1"`
	Notes              string     `json:"notes" example:"Activity untuk approval"`
	ActivityStatusId   int        `json:"activityStatusID" example:"156"`
	CreatedDate        *time.Time `json:"createdDate,omitempty" example:"2023-01-01T00:00:00.000Z"`
	CreatedBy          *string    `json:"createdBy,omitempty" example:"wensky"`
}

func NewPostActivity() *PostActivity {
	return &PostActivity{
		CreatedDate: nil,
		CreatedBy:   nil,
	}
}

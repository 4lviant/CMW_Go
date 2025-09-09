package requests

import "time"

type PatchActivity struct {
	ActivityStatusId int        `json:"activityStatusID" example:"156"`
	OpenDate         *time.Time `json:"openDate,omitempty" example:"2023-01-01T00:00:00.000Z"`
	OpenUser         *string    `json:"openUser,omitempty" example:"wensky"`
	InProgressDate   *time.Time `json:"inprogressDate,omitempty" example:"2023-01-01T00:00:00.000Z"`
	InProgressUser   *string    `json:"inprogressUser,omitempty" example:"wensky"`
	DoneDate         *time.Time `json:"doneDate,omitempty" example:"2023-01-01T00:00:00.000Z"`
	DoneUser         *string    `json:"doneUser,omitempty" example:"wensky"`
}

func NewPatchActivity() *PatchActivity {
	return &PatchActivity{
		OpenDate:       nil,
		OpenUser:       nil,
		InProgressDate: nil,
		InProgressUser: nil,
		DoneDate:       nil,
		DoneUser:       nil,
	}
}

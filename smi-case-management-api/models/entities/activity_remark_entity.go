package entities

import "time"

type ActivityRemark struct {
	Id int `json:"id"`
	// ActivityId    int        `json:"activity_id"`
	Caller        *string    `json:"caller"`
	CallerContact *string    `json:"caller_contact"`
	Remark        *string    `json:"remark"`
	CreatedDate   *time.Time `json:"created_date"`
	CreatedBy     *string    `json:"created_by"`

	Activity *Activity `json:"activity"`
}

func NewActivityRemark() *ActivityRemark {
	return &ActivityRemark{
		Caller:        nil,
		CallerContact: nil,
		Remark:        nil,
		CreatedDate:   nil,
		CreatedBy:     nil,

		Activity: NewActivity(),
	}
}

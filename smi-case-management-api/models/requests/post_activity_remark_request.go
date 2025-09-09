package requests

import "time"

type PostActivityRemark struct {
	Caller        string     `json:"caller" example:"Wensky"`
	CallerContact *string    `json:"callerContact,omitempty" example:"08123456789"`
	Remark        string     `json:"remark" example:"Activity untuk approval"`
	CreatedDate   *time.Time `json:"createdDate,omitempty" `
	CreatedBy     *string    `json:"createdBy,omitempty" example:"wensky"`
}

func NewPostActivityRemark() *PostActivityRemark {
	return &PostActivityRemark{
		CallerContact: nil,
		CreatedDate:   nil,
		CreatedBy:     nil,
	}
}

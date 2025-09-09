package entities

import "time"

type ActivityCategoryMaster struct {
	Id          int        `json:"id"`
	Name        *string    `json:"name"`
	Remark      *string    `json:"remark"`
	CreatedDate *time.Time `json:"created_date"`
	CreatedBy   *string    `json:"created_by"`
	IsDeleted   bool       `json:"is_deleted"`
}

func NewActivityCategoryMaster() *ActivityCategoryMaster {
	return &ActivityCategoryMaster{
		Name:        nil,
		Remark:      nil,
		CreatedDate: nil,
		CreatedBy:   nil,
	}
}

package entities

import "time"

type DocCategoryMaster struct {
	Id          *int       `json:"id"`
	Name        *string    `json:"name"`
	Remark      *string    `json:"remark"`
	CreatedDate *time.Time `json:"created_date"`
	CreatedBy   *string    `json:"created_by"`
	IsDeleted   bool       `json:"is_deleted"`
}

func NewDocCategoryMaster() *DocCategoryMaster {
	return &DocCategoryMaster{
		Id:          nil,
		Name:        nil,
		Remark:      nil,
		CreatedDate: nil,
		CreatedBy:   nil,
	}
}

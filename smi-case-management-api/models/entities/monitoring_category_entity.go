package entities

import (
	"time"
)

type MonitoringCategory struct {
	Id          int        `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	CreateBy    *string    `json:"create_by"`
	CreateDate  *time.Time `json:"create_date"`
	UpdateBy    *string    `json:"update_by"`
	UpdateDate  *time.Time `json:"update_date"`
	IsDeleted   bool       `json:"is_deleted"`
}

func NewMonitoringCategory() *MonitoringCategory {
	return &MonitoringCategory{
		CreateBy:   nil,
		CreateDate: nil,
		UpdateBy:   nil,
		UpdateDate: nil,
	}
}

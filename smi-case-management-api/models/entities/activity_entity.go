package entities

import (
	"time"
)

type Activities []Activity

type Activity struct {
	Id              int    `json:"id"`
	CaseId          int    `json:"case_id"`
	ActivityProcess string `json:"activity_process"`
	// ActivityCategoryId int        `json:"activity_category_id"`
	// ActivitySubjectId  int        `json:"activity_subject_id"`
	Notes            string     `json:"notes"`
	ActivityStatusId int        `json:"activity_status_id"`
	OpenDate         *time.Time `json:"open_date"`
	OpenUser         *string    `json:"open_user"`
	InProgressDate   *time.Time `json:"inprogress_date"`
	InProgressUser   *string    `json:"inprogress_user"`
	DoneDate         *time.Time `json:"done_date"`
	DoneUser         *string    `json:"done_user"`
	CreatedDate      *time.Time `json:"created_date"`
	CreatedBy        *string    `json:"created_by"`
	UpdateDate       *time.Time `json:"update_date"`
	UpdateBy         *string    `json:"update_by"`

	Case             Case                   `json:"case"`
	ActivityCategory ActivityCategoryMaster `json:"activity_category"`
	ActivitySubject  ActivitySubjectMaster  `json:"activity_subject"`
	ActivityStatus   ActivityStatusMaster   `json:"activity_status"`
	Status           Status                 `json:"status"`

	RemarkCount int `json:"remark_count"`
}

func NewActivity() *Activity {
	return &Activity{
		OpenDate:       nil,
		OpenUser:       nil,
		InProgressDate: nil,
		InProgressUser: nil,
		DoneDate:       nil,
		DoneUser:       nil,
		CreatedDate:    nil,
		CreatedBy:      nil,
		UpdateDate:     nil,

		Case:             *NewCase(),
		ActivityCategory: *NewActivityCategoryMaster(),
		ActivitySubject:  *NewActivitySubjectMaster(),
		ActivityStatus:   *NewActivityStatusMaster(),
	}
}

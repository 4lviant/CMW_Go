package entities

// Status Table
type ActivityStatusMaster struct {
	Id         int     `json:"id"`
	Name       string  `json:"name"`
	Code       *string `json:"code"`
	GroupName  *string `json:"groupName"`
	StatusDesc *string `json:"statusDesc"`
	IsDeleted  bool    `json:"is_deleted"`
}

func NewActivityStatusMaster() *ActivityStatusMaster {
	return &ActivityStatusMaster{
		Code:       nil,
		GroupName:  nil,
		StatusDesc: nil,
	}
}

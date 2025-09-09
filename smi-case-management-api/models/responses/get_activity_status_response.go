package responses

type GetActivityStatus struct {
	Id         int     `json:"id"`
	Name       string  `json:"name"`
	Code       *string `json:"code"`
	GroupName  *string `json:"groupName"`
	StatusDesc *string `json:"statusDesc"`
	IsDeleted  bool    `json:"isDeleted"`
}

func NewGetActivityStatus() *GetActivityStatus {
	return &GetActivityStatus{
		Code:       nil,
		GroupName:  nil,
		StatusDesc: nil,
	}
}

package responses

type GetActivityRemark struct {
	Id            int                        `json:"id"`
	Activity      GetActivityRemark_Activity `json:"activity"`
	Caller        *string                    `json:"caller"`
	CallerContact *string                    `json:"callerContact"`
	Remark        *string                    `json:"remark"`
	// CreatedDate   *time.Time                 `json:"createdDate"`
	CreatedDate *string `json:"createdDate"`
	CreatedBy   *string `json:"createdBy"`
}

type GetActivityRemark_Activity struct {
	Id int `json:"id"`
}

func NewGetActivityRemark() *GetActivityRemark {
	return &GetActivityRemark{
		Activity:      GetActivityRemark_Activity{},
		Caller:        nil,
		CallerContact: nil,
		Remark:        nil,
		CreatedDate:   nil,
		CreatedBy:     nil,
	}
}

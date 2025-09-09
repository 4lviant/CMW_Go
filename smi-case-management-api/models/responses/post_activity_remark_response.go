package responses

type PostActivityRemark struct {
	Id            int                         `json:"id"`
	Activity      PostActivityRemark_Activity `json:"activity"`
	Caller        *string                     `json:"caller"`
	CallerContact *string                     `json:"callerContact"`
	Remark        *string                     `json:"remark"`
	// CreatedDate   *time.Time                  `json:"createdDate,omitempty"`
	CreatedDate *string `json:"createdDate,omitempty"`
	CreatedBy   *string `json:"createdBy"`
}

type PostActivityRemark_Activity struct {
	Id int `json:"id"`
}

func NewPostActivityRemark() *PostActivityRemark {
	return &PostActivityRemark{
		Caller:        nil,
		CallerContact: nil,
		Remark:        nil,
		CreatedDate:   nil,
		CreatedBy:     nil,
	}
}

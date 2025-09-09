package responses

type GetActivity struct {
	Id               int                          `json:"id"`
	Case             GetActivity_Case             `json:"case"`
	ActivityProcess  string                       `json:"activityProcess"`
	ActivityCategory GetActivity_ActivityCategory `json:"activityCategory"`
	ActivitySubject  GetActivity_ActivitySubject  `json:"activitySubject"`
	ActivityStatus   GetActivity_ActivityStatus   `json:"activityStatus"`
	Notes            string                       `json:"notes"`
	RemarkCount      *int                         `json:"remarkCount,omitempty"`
}

type GetActivity_Case struct {
	Id int `json:"id"`
}

type GetActivity_ActivityCategory struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

type GetActivity_ActivitySubject struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

type GetActivity_ActivityStatus struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewGetActivity() *GetActivity {
	return &GetActivity{
		ActivityCategory: GetActivity_ActivityCategory{
			Name: nil,
		},
		ActivitySubject: GetActivity_ActivitySubject{
			Name: nil,
		},
		ActivityStatus: GetActivity_ActivityStatus{
			Name: nil,
		},
		RemarkCount: nil,
	}
}

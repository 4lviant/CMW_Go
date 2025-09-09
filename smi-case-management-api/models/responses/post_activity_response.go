package responses

type PostActivity struct {
	Id               int                                 `json:"id"`
	Case             PostActivity_Case                   `json:"case"`
	ActivityProcess  string                              `json:"activityProcess"`
	ActivityCategory PostActivity_ActivityCategoryMaster `json:"activityCategory"`
	ActivitySubject  PostActivity_ActivitySubjectMaster  `json:"activitySubject"`
	Notes            string                              `json:"notes"`
	ActivityStatus   PostActivity_ActivityStatusMaster   `json:"activityStatus"`
	// CreatedDate      *time.Time                          `json:"createdDate"`
	CreatedDate *string `json:"createdDate"`
	CreatedBy   *string `json:"createdBy"`
}

type PostActivity_Case struct {
	Id int `json:"id"`
}

type PostActivity_ActivityCategoryMaster struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

type PostActivity_ActivitySubjectMaster struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

type PostActivity_ActivityStatusMaster struct {
	Id         int     `json:"id"`
	Name       string  `json:"name"`
	Code       *string `json:"code"`
	GroupName  *string `json:"groupName"`
	StatusDesc *string `json:"statusDesc"`
}

func NewPostActivity() *PostActivity {
	return &PostActivity{
		ActivityCategory: PostActivity_ActivityCategoryMaster{
			Name: nil,
		},
		ActivitySubject: PostActivity_ActivitySubjectMaster{
			Name: nil,
		},
		ActivityStatus: PostActivity_ActivityStatusMaster{
			Code:       nil,
			GroupName:  nil,
			StatusDesc: nil,
		},
		CreatedDate: nil,
		CreatedBy:   nil,
	}
}

package responses

type GetRoomClass struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewGetRoomClass() *GetRoomClass {
	return &GetRoomClass{
		Name: nil,
	}
}

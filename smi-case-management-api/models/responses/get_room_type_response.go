package responses

type GetRoomType struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewGetRoomType() *GetRoomType {
	return &GetRoomType{
		Name: nil,
	}
}

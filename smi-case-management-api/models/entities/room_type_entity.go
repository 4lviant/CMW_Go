package entities

type RoomType struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewRoomType() *RoomType {
	return &RoomType{
		Name: nil,
	}
}

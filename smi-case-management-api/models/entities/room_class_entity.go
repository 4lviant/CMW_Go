package entities

type RoomClass struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewRoomClass() *RoomClass {
	return &RoomClass{
		Name: nil,
	}
}

package entities

type Provider struct {
	Id   int
	Name *string
	Code *string
}

func NewProvider() *Provider {
	return &Provider{
		Name: nil,
		Code: nil,
	}
}

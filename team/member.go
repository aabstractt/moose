package team

type Member struct {
	xuid string
	name string
}

func NewMember(xuid, name string) *Member {
	return &Member{
		xuid: xuid,
		name: name,
	}
}
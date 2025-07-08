package team

import "strconv"

const (
	SizeFFA Size = iota + 1
	Size2v2
	Size3v3
	Size4v4
	Size5v5
)

type Size uint32

func (tz Size) DisplayName() string {
	if tz <= 1 {
		return "FFA"
	}

	return "To" + strconv.Itoa(int(tz))
}

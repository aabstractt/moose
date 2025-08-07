package handler

import (
	"math"

	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/participant"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/player"
)

type moveHandler struct{}

func (moveHandler) HandleMove(p *player.Player, ctx *context.MoveContext) {
	part := participant.ByXUID(p.XUID())
	if part == nil {
		return
	}

	prop := match.Current()
	if prop == nil {
		panic("participant/handler/move_handler: No current match found")
	}

	var worldSize int
	if part.Practice() {
		worldSize = int(prop.Practice().WorldSize())
	} else {
		worldSize = int(prop.Border().CurrentSize())
	}

	if worldSize >= 300 && part.Spectating() && !part.Staff() {
		worldSize = 300
	}

	from := p.Position()
	to := ctx.To()

	x, _, z := from.Sub(to).Elem()
	if math.Abs(x) == 0.5 && math.Abs(z) == 0.5 {
		return
	}

	if from.X()-0.5 == to.X() && from.Z()-0.5 == to.Z() {
		return
	}

	if from.X()+0.5 == to.X() && from.Z()+0.5 == to.Z() {
		return
	}

	prop.MustBeInside(p, cube.PosFromVec3(to), worldSize)
}

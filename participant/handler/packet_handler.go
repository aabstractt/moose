package handler

import (
	_ "unsafe"

	"github.com/aabstractt/moose/participant"
	"github.com/bedrock-gophers/intercept/intercept"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/session"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	"github.com/sandertv/gophertunnel/minecraft/text"
)

type packetHandler struct{ intercept.Handler }

func init() {
	intercept.Hook(&packetHandler{})
}

func (packetHandler) HandleClientPacket(_ *intercept.Context, _ packet.Packet) {}

func (packetHandler) HandleServerPacket(ctx *intercept.Context, pkt packet.Packet) {
	conn := ctx.Val()

	switch pk := pkt.(type) {
	case *packet.SetActorData:
		if part := participant.ByXUID(conn.IdentityData().XUID); part == nil {
			return
		} else if sess := part.Session(); sess == nil {
			return
		} else if ent, ok := entity_from_runtime_id(sess, pk.EntityRuntimeID); !ok || ent == nil {
			return
		} else {
			ent.ExecWorld(func(tx *world.Tx, e world.Entity) {
				if p, ok := e.(*player.Player); !ok || p == nil {
					panic("should never happen")
				} else if targetPart := participant.ByXUID(p.XUID()); targetPart == nil || targetPart == part {
					return
				} else {
					pk.EntityMetadata[protocol.EntityDataKeyName] = text.Colourf("<red>" + p.Name() + "</red>")
				}
			})
		}
	}
}

//go:linkname entity_from_runtime_id github.com/df-mc/dragonfly/server/session.(*Session).entityFromRuntimeID
func entity_from_runtime_id(s *session.Session, id uint64) (*world.EntityHandle, bool)

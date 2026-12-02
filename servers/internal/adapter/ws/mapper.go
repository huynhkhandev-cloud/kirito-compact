package ws

import (
	"errors"

	"kirito/servers/internal/app/auth"
	"kirito/servers/internal/app/play"
	"kirito/servers/internal/app/zone"
	"kirito/servers/internal/gen/pb"
)

// eventToPB converts a zone event into a wire message. This file and the
// session are the only places that know about the protobuf types.
func eventToPB(ev zone.Event) *pb.ServerMessage {
	switch e := ev.(type) {
	case zone.Snapshot:
		ents := make([]*pb.EntitySpawned, len(e.Entities))
		for i, v := range e.Entities {
			ents[i] = viewToPB(v)
		}
		return &pb.ServerMessage{Payload: &pb.ServerMessage_WorldSnapshot{WorldSnapshot: &pb.WorldSnapshot{
			MapId: uint32(e.MapID), Zone: uint32(e.Zone), SelfId: uint32(e.SelfID),
			Width: e.Width, Height: e.Height, Entities: ents, Tick: e.Tick,
		}}}
	case zone.Spawned:
		return &pb.ServerMessage{Payload: &pb.ServerMessage_EntitySpawned{EntitySpawned: viewToPB(e.Entity)}}
	case zone.Despawned:
		return &pb.ServerMessage{Payload: &pb.ServerMessage_EntityDespawned{EntityDespawned: &pb.EntityDespawned{Id: uint32(e.ID)}}}
	case zone.Delta:
		states := make([]*pb.EntityState, len(e.Entities))
		for i, s := range e.Entities {
			states[i] = &pb.EntityState{Id: uint32(s.ID), X: s.Pos.X, Y: s.Pos.Y}
		}
		return &pb.ServerMessage{Payload: &pb.ServerMessage_StateDelta{StateDelta: &pb.StateDelta{
			Tick: e.Tick, LastInputSeq: e.LastInputSeq, Entities: states,
		}}}
	default:
		return nil
	}
}

func viewToPB(v zone.EntityView) *pb.EntitySpawned {
	return &pb.EntitySpawned{Id: uint32(v.ID), Name: v.Name, Race: pb.Race(v.Race), X: v.Pos.X, Y: v.Pos.Y}
}

func errorMsg(ack uint32, code pb.ErrorCode, msg string) *pb.ServerMessage {
	return &pb.ServerMessage{AckSeq: ack, Payload: &pb.ServerMessage_Error{Error: &pb.ErrorInfo{Code: code, Detail: msg}}}
}

// appErrorToPB maps use-case errors to codes and player-safe messages.
// ok is false for unexpected errors, which callers must log.
func appErrorToPB(err error) (code pb.ErrorCode, msg string, ok bool) {
	var inv auth.InvalidInputError
	switch {
	case errors.As(err, &inv):
		return pb.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, inv.Error(), true
	case errors.Is(err, auth.ErrInvalidCredentials):
		return pb.ErrorCode_ERROR_CODE_INVALID_CREDENTIALS, err.Error(), true
	case errors.Is(err, auth.ErrRateLimited):
		return pb.ErrorCode_ERROR_CODE_RATE_LIMITED, err.Error(), true
	case errors.Is(err, auth.ErrAlreadyExists):
		return pb.ErrorCode_ERROR_CODE_ALREADY_EXISTS, err.Error(), true
	case errors.Is(err, play.ErrAlreadyOnline):
		return pb.ErrorCode_ERROR_CODE_ALREADY_EXISTS, "character is already in the world", true
	case errors.Is(err, zone.ErrZoneFull):
		return pb.ErrorCode_ERROR_CODE_ZONE_FULL, "all zones of this map are full", true
	case errors.Is(err, zone.ErrBusy):
		return pb.ErrorCode_ERROR_CODE_SERVER_BUSY, "server busy, try again", true
	default:
		return pb.ErrorCode_ERROR_CODE_INTERNAL, "internal error", false
	}
}

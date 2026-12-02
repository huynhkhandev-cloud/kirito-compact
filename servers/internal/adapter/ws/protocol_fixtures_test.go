package ws

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"google.golang.org/protobuf/proto"

	"kirito/servers/internal/gen/pb"
)

// Protocol fixtures are the contract between the Go server and the GDScript
// client: the client test suite decodes/encodes the same files.
// Regenerate with: UPDATE_FIXTURES=1 go test ./internal/adapter/ws -run TestProtocolFixtures
const fixtureDir = "../../../../data/test_vectors/protocol"

func protocolFixtures() map[string]proto.Message {
	return map[string]proto.Message{
		"server_snapshot.bin": &pb.ServerMessage{AckSeq: 7, Payload: &pb.ServerMessage_WorldSnapshot{WorldSnapshot: &pb.WorldSnapshot{
			MapId: 1, Zone: 2, SelfId: 3, Width: 2560, Height: 720, Tick: 99,
			Entities: []*pb.EntitySpawned{
				{Id: 1, Name: "Alpha", Race: pb.Race_RACE_HUMAN, X: -5, Y: 600},
				{Id: 3, Name: "Bravo", Race: pb.Race_RACE_SAGE, X: 200, Y: -1},
			},
		}}},
		"server_delta.bin": &pb.ServerMessage{Payload: &pb.ServerMessage_StateDelta{StateDelta: &pb.StateDelta{
			Tick: 100, LastInputSeq: 42, Entities: []*pb.EntityState{{Id: 1, X: -300, Y: 70000}, {Id: 3, X: 0, Y: 5}},
		}}},
		"server_error.bin": &pb.ServerMessage{AckSeq: 2, Payload: &pb.ServerMessage_Error{Error: &pb.ErrorInfo{
			Code: pb.ErrorCode_ERROR_CODE_ZONE_FULL, Detail: "full",
		}}},
		"server_auth.bin": &pb.ServerMessage{AckSeq: 1, Payload: &pb.ServerMessage_AuthResult{AuthResult: &pb.AuthResult{
			SessionToken: "tok", CharacterName: "Asuna",
		}}},
		"client_move.bin": &pb.ClientMessage{Seq: 5, Payload: &pb.ClientMessage_Move{Move: &pb.MoveInput{InputSeq: 9, DirX: -127, DirY: 64}}},
		"client_register.bin": &pb.ClientMessage{Seq: 1, Payload: &pb.ClientMessage_Register{Register: &pb.RegisterRequest{
			Username: "kirito", Password: "password1", CharacterName: "Kirito", Race: pb.Race_RACE_WARRIOR,
		}}},
	}
}

func TestProtocolFixtures(t *testing.T) {
	update := os.Getenv("UPDATE_FIXTURES") == "1"
	for name, msg := range protocolFixtures() {
		want, err := proto.MarshalOptions{Deterministic: true}.Marshal(msg)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(fixtureDir, name)
		if update {
			if err := os.MkdirAll(fixtureDir, 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, want, 0o600); err != nil {
				t.Fatal(err)
			}
			continue
		}
		got, err := os.ReadFile(path) //nolint:gosec // test fixture path
		if err != nil {
			t.Fatalf("%s: %v (run with UPDATE_FIXTURES=1)", name, err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is stale; regenerate with UPDATE_FIXTURES=1", name)
		}
	}
}

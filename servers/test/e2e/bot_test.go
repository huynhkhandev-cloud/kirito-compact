//go:build e2e

// Package e2e drives a running gameserver with headless bots over a real WebSocket.
package e2e

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"
	"time"

	"github.com/coder/websocket"
	"google.golang.org/protobuf/proto"

	"kirito/servers/internal/gen/pb"
)

const deadline = 5 * time.Second

type bot struct {
	t    *testing.T
	conn *websocket.Conn
	seq  uint32
}

func newBot(t *testing.T) *bot {
	t.Helper()
	url := os.Getenv("E2E_SERVER_URL")
	if url == "" {
		url = "ws://localhost:7777/ws"
	}
	ctx, cancel := context.WithTimeout(context.Background(), deadline)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		t.Fatalf("dial %s: %v", url, err)
	}
	t.Cleanup(func() { _ = conn.CloseNow() })
	return &bot{t: t, conn: conn}
}

func (b *bot) send(m *pb.ClientMessage) uint32 {
	b.t.Helper()
	b.seq++
	m.Seq = b.seq
	data, err := proto.Marshal(m)
	if err != nil {
		b.t.Fatal(err)
	}
	if err := b.conn.Write(context.Background(), websocket.MessageBinary, data); err != nil {
		b.t.Fatal(err)
	}
	return b.seq
}

// await reads until match succeeds; it fails the test on error replies or timeout.
func (b *bot) await(what string, match func(*pb.ServerMessage) bool) *pb.ServerMessage {
	b.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), deadline)
	defer cancel()
	for {
		_, data, err := b.conn.Read(ctx)
		if err != nil {
			b.t.Fatalf("waiting for %s: %v", what, err)
		}
		var m pb.ServerMessage
		if err := proto.Unmarshal(data, &m); err != nil {
			b.t.Fatal(err)
		}
		if e := m.GetError(); e != nil {
			b.t.Fatalf("waiting for %s: server error %v: %s", what, e.GetCode(), e.GetDetail())
		}
		if match(&m) {
			return &m
		}
	}
}

func (b *bot) register(user, name string) {
	b.send(&pb.ClientMessage{Payload: &pb.ClientMessage_Register{Register: &pb.RegisterRequest{
		Username: user, Password: "e2e-password", CharacterName: name, Race: pb.Race_RACE_SAGE,
	}}})
	b.await("auth result", func(m *pb.ServerMessage) bool { return m.GetAuthResult() != nil })
}

func (b *bot) login(user string) {
	b.send(&pb.ClientMessage{Payload: &pb.ClientMessage_Login{Login: &pb.LoginRequest{Username: user, Password: "e2e-password"}}})
	b.await("auth result", func(m *pb.ServerMessage) bool { return m.GetAuthResult() != nil })
}

func (b *bot) enter() *pb.WorldSnapshot {
	b.send(&pb.ClientMessage{Payload: &pb.ClientMessage_EnterWorld{EnterWorld: &pb.EnterWorldRequest{}}})
	return b.await("snapshot", func(m *pb.ServerMessage) bool { return m.GetWorldSnapshot() != nil }).GetWorldSnapshot()
}

func randName(t *testing.T) string {
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		t.Fatal(err)
	}
	return "b" + hex.EncodeToString(buf)
}

func findSelf(s *pb.WorldSnapshot) *pb.EntitySpawned {
	for _, e := range s.GetEntities() {
		if e.GetId() == s.GetSelfId() {
			return e
		}
	}
	return nil
}

func TestTwoPlayersSeeEachOther(t *testing.T) {
	userA, userB := randName(t), randName(t)
	a, b := newBot(t), newBot(t)
	a.register(userA, userA)
	b.register(userB, userB)

	snapA := a.enter()
	snapB := b.enter() // zones fill in order, so both land in the same zone
	if snapB.GetZone() != snapA.GetZone() {
		t.Fatalf("bots in different zones: %d vs %d", snapA.GetZone(), snapB.GetZone())
	}
	a.await("spawn of B", func(m *pb.ServerMessage) bool {
		return m.GetEntitySpawned().GetId() == snapB.GetSelfId()
	})

	startX := findSelf(snapA).GetX()
	a.send(&pb.ClientMessage{Payload: &pb.ClientMessage_Move{Move: &pb.MoveInput{InputSeq: 1, DirX: 127}}})
	b.await("A moving right", func(m *pb.ServerMessage) bool {
		for _, e := range m.GetStateDelta().GetEntities() {
			if e.GetId() == snapA.GetSelfId() && e.GetX() > startX+20 {
				return true
			}
		}
		return false
	})
	a.send(&pb.ClientMessage{Payload: &pb.ClientMessage_Move{Move: &pb.MoveInput{InputSeq: 2}}})
	// Wait until A's own delta acknowledges the stop, so the saved position is final.
	var lastX int32
	a.await("stop ack", func(m *pb.ServerMessage) bool {
		for _, e := range m.GetStateDelta().GetEntities() {
			if e.GetId() == snapA.GetSelfId() {
				lastX = e.GetX()
			}
		}
		return m.GetStateDelta().GetLastInputSeq() == 2
	})

	_ = a.conn.Close(websocket.StatusNormalClosure, "")
	b.await("despawn of A", func(m *pb.ServerMessage) bool {
		return m.GetEntityDespawned().GetId() == snapA.GetSelfId()
	})

	// A logs in again: the saved position must be restored (not the spawn point).
	a2 := newBot(t)
	a2.login(userA)
	snap := a2.enter()
	if self := findSelf(snap); self.GetX() <= startX || (lastX != 0 && self.GetX() < lastX) {
		t.Errorf("position not restored: got x=%d, start=%d, last seen=%d", self.GetX(), startX, lastX)
	}
}

func TestInvalidLoginIsRejected(t *testing.T) {
	b := newBot(t)
	b.send(&pb.ClientMessage{Payload: &pb.ClientMessage_Login{Login: &pb.LoginRequest{Username: randName(t), Password: "wrong-password"}}})
	ctx, cancel := context.WithTimeout(context.Background(), deadline)
	defer cancel()
	_, data, err := b.conn.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var m pb.ServerMessage
	_ = proto.Unmarshal(data, &m)
	if m.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_INVALID_CREDENTIALS {
		t.Errorf("got %v", &m)
	}
}

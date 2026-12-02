package ws

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	"kirito/servers/internal/app/apperr"
	"kirito/servers/internal/app/auth"
	"kirito/servers/internal/app/play"
	"kirito/servers/internal/app/zone"
	"kirito/servers/internal/domain/character"
	"kirito/servers/internal/domain/world"
	"kirito/servers/internal/gen/pb"
)

// ---- fakes ----

type fakeAuth struct{ accounts map[string]uuid.UUID }

func (f *fakeAuth) Register(_ context.Context, in auth.RegisterInput) (auth.Result, error) {
	if in.Username == "" {
		return auth.Result{}, auth.InvalidInputError{Err: errors.New("bad username")}
	}
	return auth.Result{Token: "t", AccountID: f.accounts[in.Username], CharacterName: in.CharacterName}, nil
}

func (f *fakeAuth) Login(_ context.Context, in auth.LoginInput) (auth.Result, error) {
	if in.Password != "pw" {
		return auth.Result{}, auth.ErrInvalidCredentials
	}
	return auth.Result{Token: "t", AccountID: f.accounts[in.Username], CharacterName: in.Username}, nil
}

type memRepo struct {
	chars map[uuid.UUID]character.Character
}

func (m *memRepo) FindByAccount(_ context.Context, id uuid.UUID) (character.Character, error) {
	c, ok := m.chars[id]
	if !ok {
		return character.Character{}, apperr.ErrNotFound
	}
	return c, nil
}
func (m *memRepo) SaveLocation(context.Context, uuid.UUID, uint16, world.Vec2) error { return nil }

var testMap = world.MapDef{ID: 1, Name: "A", Width: 1000, Height: 1000, Spawn: world.Vec2{X: 100, Y: 100}, Zones: 1, Capacity: 10}

func newTestServer(t *testing.T) (*httptest.Server, *Gateway) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	reg := zone.NewRegistry([]world.MapDef{testMap}, zone.Config{TickHz: 20, BroadcastEvery: 2, InboxSize: 64, Speed: 240})
	reg.Start(ctx)
	fa := &fakeAuth{accounts: map[string]uuid.UUID{}}
	repo := &memRepo{chars: map[uuid.UUID]character.Character{}}
	for _, n := range []string{"alice", "bob"} {
		id := uuid.New()
		fa.accounts[n] = id
		repo.chars[id] = character.Character{ID: uuid.New(), AccountID: id, Name: character.Name(n), Race: 1, MapID: 1, Pos: testMap.Spawn}
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	gw := NewGateway(ctx, fa, play.NewService(repo, reg, 1), log, []string{"allowed.test"}, 64)
	srv := httptest.NewServer(NewMux(gw, log, map[string]Checker{"ok": func(context.Context) error { return nil }}))
	t.Cleanup(func() { srv.Close(); cancel(); gw.Wait(); reg.Wait() })
	return srv, gw
}

type client struct {
	t    *testing.T
	conn *websocket.Conn
	seq  uint32
}

func dial(t *testing.T, srv *httptest.Server) *client {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.CloseNow() })
	return &client{t: t, conn: conn}
}

func (c *client) send(m *pb.ClientMessage) {
	c.t.Helper()
	c.seq++
	m.Seq = c.seq
	data, _ := proto.Marshal(m)
	if err := c.conn.Write(context.Background(), websocket.MessageBinary, data); err != nil {
		c.t.Fatal(err)
	}
}

// recvUntil reads messages until match returns true or the deadline passes.
func (c *client) recvUntil(match func(*pb.ServerMessage) bool) *pb.ServerMessage {
	c.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for {
		_, data, err := c.conn.Read(ctx)
		if err != nil {
			c.t.Fatalf("read: %v", err)
		}
		var m pb.ServerMessage
		if err := proto.Unmarshal(data, &m); err != nil {
			c.t.Fatal(err)
		}
		if match(&m) {
			return &m
		}
	}
}

func (c *client) login(name string) {
	c.send(&pb.ClientMessage{Payload: &pb.ClientMessage_Login{Login: &pb.LoginRequest{Username: name, Password: "pw"}}})
	if m := c.recvUntil(func(*pb.ServerMessage) bool { return true }); m.GetAuthResult() == nil {
		c.t.Fatalf("login failed: %v", m)
	}
}

func (c *client) enter() *pb.WorldSnapshot {
	c.send(&pb.ClientMessage{Payload: &pb.ClientMessage_EnterWorld{EnterWorld: &pb.EnterWorldRequest{}}})
	return c.recvUntil(func(m *pb.ServerMessage) bool { return m.GetWorldSnapshot() != nil }).GetWorldSnapshot()
}

// ---- tests ----

func TestTwoPlayersSeeEachOther(t *testing.T) {
	srv, _ := newTestServer(t)
	a, b := dial(t, srv), dial(t, srv)
	a.login("alice")
	snapA := a.enter()
	b.login("bob")
	snapB := b.enter()
	if len(snapB.GetEntities()) != 2 {
		t.Fatalf("bob snapshot has %d entities", len(snapB.GetEntities()))
	}
	spawned := a.recvUntil(func(m *pb.ServerMessage) bool { return m.GetEntitySpawned() != nil })
	if spawned.GetEntitySpawned().GetId() != snapB.GetSelfId() {
		t.Errorf("alice saw spawn of %d, want %d", spawned.GetEntitySpawned().GetId(), snapB.GetSelfId())
	}

	a.send(&pb.ClientMessage{Payload: &pb.ClientMessage_Move{Move: &pb.MoveInput{InputSeq: 1, DirX: 127}}})
	b.recvUntil(func(m *pb.ServerMessage) bool {
		for _, e := range m.GetStateDelta().GetEntities() {
			if e.GetId() == snapA.GetSelfId() && e.GetX() > testMap.Spawn.X {
				return true
			}
		}
		return false
	})

	_ = a.conn.Close(websocket.StatusNormalClosure, "")
	gone := b.recvUntil(func(m *pb.ServerMessage) bool { return m.GetEntityDespawned() != nil })
	if gone.GetEntityDespawned().GetId() != snapA.GetSelfId() {
		t.Errorf("despawned %d", gone.GetEntityDespawned().GetId())
	}
}

// Regression: ISSUE-001 — logging in from a second device put the same character in the world twice.
// Found by /qa on 2026-12-02
// Report: .gstack/qa-reports/qa-report-gameserver-2026-12-02.md
func TestSecondSessionCannotEnterSameCharacter(t *testing.T) {
	srv, _ := newTestServer(t)
	first, second := dial(t, srv), dial(t, srv)
	first.login("alice")
	first.enter()
	second.login("alice")
	second.send(&pb.ClientMessage{Payload: &pb.ClientMessage_EnterWorld{EnterWorld: &pb.EnterWorldRequest{}}})
	got := second.recvUntil(func(*pb.ServerMessage) bool { return true })
	if got.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_ALREADY_EXISTS {
		t.Fatalf("second session got %v, want ALREADY_EXISTS", got)
	}
	// Once the first session disconnects, the second one may enter.
	_ = first.conn.Close(websocket.StatusNormalClosure, "")
	deadline := time.Now().Add(2 * time.Second)
	for {
		second.send(&pb.ClientMessage{Payload: &pb.ClientMessage_EnterWorld{EnterWorld: &pb.EnterWorldRequest{}}})
		m := second.recvUntil(func(m *pb.ServerMessage) bool { return m.GetError() != nil || m.GetWorldSnapshot() != nil })
		if m.GetWorldSnapshot() != nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("still rejected after first session closed: %v", m)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// Regression: ISSUE-002 — a second EnterWorld from an in-world session answered UNAUTHENTICATED "log in first".
// Found by /qa on 2026-12-02
// Report: .gstack/qa-reports/qa-report-gameserver-2026-12-02.md
func TestEnterWorldTwiceIsInvalidArgument(t *testing.T) {
	srv, _ := newTestServer(t)
	c := dial(t, srv)
	c.login("alice")
	c.enter()
	c.send(&pb.ClientMessage{Payload: &pb.ClientMessage_EnterWorld{EnterWorld: &pb.EnterWorldRequest{}}})
	got := c.recvUntil(func(m *pb.ServerMessage) bool { return m.GetError() != nil })
	if got.GetError().GetCode() != pb.ErrorCode_ERROR_CODE_INVALID_ARGUMENT || got.GetAckSeq() != c.seq {
		t.Errorf("got %v, want INVALID_ARGUMENT ack %d", got, c.seq)
	}
}

func TestPingAndProtocolErrors(t *testing.T) {
	srv, _ := newTestServer(t)
	c := dial(t, srv)

	c.send(&pb.ClientMessage{Payload: &pb.ClientMessage_Ping{Ping: &pb.Ping{ClientTimeMs: 42}}})
	if p := c.recvUntil(func(*pb.ServerMessage) bool { return true }).GetPong(); p.GetClientTimeMs() != 42 || p.GetServerTimeMs() == 0 {
		t.Errorf("pong = %v", p)
	}

	expectErr := func(m *pb.ClientMessage, code pb.ErrorCode) {
		t.Helper()
		c.send(m)
		got := c.recvUntil(func(*pb.ServerMessage) bool { return true })
		if got.GetError().GetCode() != code || got.GetAckSeq() != c.seq {
			t.Errorf("got %v, want error %v ack %d", got, code, c.seq)
		}
	}
	expectErr(&pb.ClientMessage{Payload: &pb.ClientMessage_Move{Move: &pb.MoveInput{InputSeq: 1}}}, pb.ErrorCode_ERROR_CODE_UNAUTHENTICATED)
	expectErr(&pb.ClientMessage{Payload: &pb.ClientMessage_EnterWorld{EnterWorld: &pb.EnterWorldRequest{}}}, pb.ErrorCode_ERROR_CODE_UNAUTHENTICATED)
	expectErr(&pb.ClientMessage{}, pb.ErrorCode_ERROR_CODE_INVALID_ARGUMENT)
	expectErr(&pb.ClientMessage{Payload: &pb.ClientMessage_Login{Login: &pb.LoginRequest{Username: "alice", Password: "bad"}}}, pb.ErrorCode_ERROR_CODE_INVALID_CREDENTIALS)
	expectErr(&pb.ClientMessage{Payload: &pb.ClientMessage_Register{Register: &pb.RegisterRequest{}}}, pb.ErrorCode_ERROR_CODE_INVALID_ARGUMENT)

	c.send(&pb.ClientMessage{Payload: &pb.ClientMessage_Register{Register: &pb.RegisterRequest{Username: "alice", CharacterName: "alice"}}})
	if c.recvUntil(func(*pb.ServerMessage) bool { return true }).GetAuthResult() == nil {
		t.Fatal("register failed")
	}
	expectErr(&pb.ClientMessage{Payload: &pb.ClientMessage_Login{Login: &pb.LoginRequest{Username: "alice", Password: "pw"}}}, pb.ErrorCode_ERROR_CODE_INVALID_ARGUMENT)
	expectErr(&pb.ClientMessage{Payload: &pb.ClientMessage_EnterWorld{EnterWorld: &pb.EnterWorldRequest{MapId: 70000}}}, pb.ErrorCode_ERROR_CODE_INVALID_ARGUMENT)
}

func expectClosed(t *testing.T, c *client) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for {
		if _, _, err := c.conn.Read(ctx); err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				t.Fatal("connection was not closed")
			}
			return
		}
	}
}

func TestAuthDeadline(t *testing.T) {
	srv, gw := newTestServer(t)
	gw.authDeadline = 100 * time.Millisecond
	expectClosed(t, dial(t, srv))
}

func TestTextFrameAndGarbageCloseConnection(t *testing.T) {
	srv, _ := newTestServer(t)
	c := dial(t, srv)
	_ = c.conn.Write(context.Background(), websocket.MessageText, []byte("hi"))
	expectClosed(t, c)

	c = dial(t, srv)
	_ = c.conn.Write(context.Background(), websocket.MessageBinary, []byte{0xff, 0xff, 0xff})
	expectClosed(t, c)
}

func TestOversizedFrameClosesConnection(t *testing.T) {
	srv, _ := newTestServer(t)
	c := dial(t, srv)
	_ = c.conn.Write(context.Background(), websocket.MessageBinary, make([]byte, maxMessageSize+1))
	expectClosed(t, c)
}

func TestMessageFloodClosesConnection(t *testing.T) {
	srv, _ := newTestServer(t)
	c := dial(t, srv)
	ping, _ := proto.Marshal(&pb.ClientMessage{Payload: &pb.ClientMessage_Ping{Ping: &pb.Ping{}}})
	for range maxMsgPerSec + 5 {
		if err := c.conn.Write(context.Background(), websocket.MessageBinary, ping); err != nil {
			break
		}
	}
	expectClosed(t, c)
}

func TestOriginRejectedAndHealth(t *testing.T) {
	srv, _ := newTestServer(t)
	_, resp, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(srv.URL, "http")+"/ws",
		&websocket.DialOptions{HTTPHeader: http.Header{"Origin": []string{"http://evil.test"}}})
	if err == nil || resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Errorf("foreign origin accepted: %v", err)
	}
	for _, path := range []string{"/healthz", "/readyz"} {
		r, err := http.Get(srv.URL + path)
		if err != nil || r.StatusCode != http.StatusOK {
			t.Errorf("%s = %v, %v", path, r, err)
		}
		_ = r.Body.Close()
	}
}

func TestReadyzFailure(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := NewMux(http.NotFoundHandler(), log, map[string]Checker{"db": func(context.Context) error { return errors.New("down") }})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("code = %d", rec.Code)
	}
	if s := NewServer(":0", mux); s.ReadHeaderTimeout == 0 {
		t.Error("missing timeouts")
	}
}

func TestMapperEdgeCases(t *testing.T) {
	if eventToPB(nil) != nil {
		t.Error("nil event mapped")
	}
	cases := map[error]pb.ErrorCode{
		auth.ErrRateLimited:    pb.ErrorCode_ERROR_CODE_RATE_LIMITED,
		auth.ErrAlreadyExists:  pb.ErrorCode_ERROR_CODE_ALREADY_EXISTS,
		zone.ErrZoneFull:       pb.ErrorCode_ERROR_CODE_ZONE_FULL,
		play.ErrAlreadyOnline:  pb.ErrorCode_ERROR_CODE_ALREADY_EXISTS,
		zone.ErrBusy:           pb.ErrorCode_ERROR_CODE_SERVER_BUSY,
		errors.New("surprise"): pb.ErrorCode_ERROR_CODE_INTERNAL,
	}
	for err, want := range cases {
		if code, _, _ := appErrorToPB(err); code != want {
			t.Errorf("%v -> %v, want %v", err, code, want)
		}
	}
	if clientIP("10.0.0.1:5555") != "10.0.0.1" || clientIP("garbage") != "garbage" {
		t.Error("clientIP parsing")
	}
}

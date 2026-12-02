package ws

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	"kirito/servers/internal/app/auth"
	"kirito/servers/internal/app/play"
	"kirito/servers/internal/app/zone"
	"kirito/servers/internal/domain/world"
	"kirito/servers/internal/gen/pb"
)

// Timeouts and limits for a connection.
const (
	defaultAuthDeadline = 10 * time.Second
	writeTimeout        = 5 * time.Second
	pingInterval        = 15 * time.Second
	leaveTimeout        = 3 * time.Second
	maxMsgPerSec        = 60
	maxMessageSize      = 4096
)

var errSlowConsumer = errors.New("slow consumer")

type state int

const (
	stateAwaitAuth state = iota
	stateAuthenticated
	stateInWorld
)

// outbound is either a zone event (mapped lazily by the writer) or a ready message.
type outbound struct {
	ev  zone.Event
	msg *pb.ServerMessage
}

type session struct {
	id      zone.SessionID
	conn    *websocket.Conn
	gw      *Gateway
	log     *slog.Logger
	ip      string
	out     chan outbound
	cancel  context.CancelCauseFunc
	state   state // owned by the read goroutine
	authed  atomic.Bool
	account uuid.UUID
	pres    play.Presence

	windowStart time.Time
	windowCount int
}

// Send implements zone.Outbox. It is called from zone goroutines and never blocks.
func (s *session) Send(ev zone.Event) bool {
	select {
	case s.out <- outbound{ev: ev}:
		return true
	default:
		s.cancel(errSlowConsumer)
		return false
	}
}

func (s *session) reply(msg *pb.ServerMessage) {
	select {
	case s.out <- outbound{msg: msg}:
	default:
		s.cancel(errSlowConsumer)
	}
}

func (s *session) run(parent context.Context) {
	ctx, cancel := context.WithCancelCause(parent)
	s.cancel = cancel
	defer cancel(nil)

	go s.writeLoop(ctx)
	authTimer := time.AfterFunc(s.gw.authDeadline, func() {
		if !s.authed.Load() {
			cancel(errors.New("auth deadline exceeded"))
		}
	})
	defer authTimer.Stop()

	err := s.readLoop(ctx)
	s.leave()
	status := websocket.StatusNormalClosure
	if cause := context.Cause(ctx); cause != nil && !errors.Is(cause, context.Canceled) {
		err = cause
		status = websocket.StatusPolicyViolation
	}
	s.log.Debug("session closed", "reason", err)
	_ = s.conn.Close(status, "")
}

func (s *session) readLoop(ctx context.Context) error {
	for {
		typ, data, err := s.conn.Read(ctx)
		if err != nil {
			return err
		}
		if typ != websocket.MessageBinary {
			return errors.New("text frames are not supported")
		}
		if !s.withinRate() {
			return errors.New("message rate exceeded")
		}
		var msg pb.ClientMessage
		if err := proto.Unmarshal(data, &msg); err != nil {
			return errors.New("malformed message")
		}
		s.handle(ctx, &msg)
	}
}

func (s *session) writeLoop(ctx context.Context) {
	ping := time.NewTicker(pingInterval)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ping.C:
			pctx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := s.conn.Ping(pctx)
			cancel()
			if err != nil {
				s.cancel(err)
				return
			}
		case o := <-s.out:
			if err := s.write(ctx, o); err != nil {
				s.cancel(err)
				return
			}
		}
	}
}

func (s *session) write(ctx context.Context, o outbound) error {
	msg := o.msg
	if msg == nil {
		if msg = eventToPB(o.ev); msg == nil {
			return nil
		}
	}
	data, err := proto.Marshal(msg)
	if err != nil {
		return err
	}
	wctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return s.conn.Write(wctx, websocket.MessageBinary, data)
}

func (s *session) withinRate() bool {
	now := time.Now()
	if now.Sub(s.windowStart) >= time.Second {
		s.windowStart, s.windowCount = now, 0
	}
	s.windowCount++
	return s.windowCount <= maxMsgPerSec
}

func (s *session) handle(ctx context.Context, m *pb.ClientMessage) {
	switch p := m.GetPayload().(type) {
	case *pb.ClientMessage_Ping:
		s.reply(&pb.ServerMessage{AckSeq: m.GetSeq(), Payload: &pb.ServerMessage_Pong{Pong: &pb.Pong{
			ClientTimeMs: p.Ping.GetClientTimeMs(), ServerTimeMs: uint64(time.Now().UnixMilli()),
		}}})
	case *pb.ClientMessage_Register:
		s.authenticate(ctx, m.GetSeq(), func() (auth.Result, error) {
			r := p.Register
			return s.gw.auth.Register(ctx, auth.RegisterInput{
				Username: r.GetUsername(), Password: r.GetPassword(), CharacterName: r.GetCharacterName(),
				Race: int(r.GetRace()), ClientIP: s.ip,
			})
		})
	case *pb.ClientMessage_Login:
		s.authenticate(ctx, m.GetSeq(), func() (auth.Result, error) {
			return s.gw.auth.Login(ctx, auth.LoginInput{Username: p.Login.GetUsername(), Password: p.Login.GetPassword(), ClientIP: s.ip})
		})
	case *pb.ClientMessage_EnterWorld:
		s.enterWorld(ctx, m.GetSeq(), p.EnterWorld.GetMapId())
	case *pb.ClientMessage_Move:
		s.move(m.GetSeq(), p.Move)
	default:
		s.reply(errorMsg(m.GetSeq(), pb.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "empty or unknown message"))
	}
}

func (s *session) authenticate(ctx context.Context, seq uint32, do func() (auth.Result, error)) {
	if s.state != stateAwaitAuth {
		s.reply(errorMsg(seq, pb.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "already authenticated"))
		return
	}
	res, err := do()
	if err != nil {
		s.fail(ctx, seq, err)
		return
	}
	s.state, s.account = stateAuthenticated, res.AccountID
	s.authed.Store(true)
	s.reply(&pb.ServerMessage{AckSeq: seq, Payload: &pb.ServerMessage_AuthResult{AuthResult: &pb.AuthResult{
		SessionToken: res.Token, CharacterName: res.CharacterName,
	}}})
}

func (s *session) enterWorld(ctx context.Context, seq, mapID uint32) {
	if s.state == stateInWorld {
		s.reply(errorMsg(seq, pb.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "already in the world"))
		return
	}
	if s.state != stateAuthenticated {
		s.reply(errorMsg(seq, pb.ErrorCode_ERROR_CODE_UNAUTHENTICATED, "log in first"))
		return
	}
	if mapID > 0xFFFF {
		s.reply(errorMsg(seq, pb.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "invalid map"))
		return
	}
	pres, err := s.gw.play.EnterWorld(ctx, s.id, s.account, uint16(mapID), s)
	if err != nil {
		s.fail(ctx, seq, err)
		return
	}
	s.state, s.pres = stateInWorld, pres
}

func (s *session) move(seq uint32, m *pb.MoveInput) {
	if s.state != stateInWorld {
		s.reply(errorMsg(seq, pb.ErrorCode_ERROR_CODE_UNAUTHENTICATED, "enter the world first"))
		return
	}
	if err := s.gw.play.Move(s.pres, m.GetInputSeq(), world.NewDir(m.GetDirX(), m.GetDirY())); err != nil {
		s.reply(errorMsg(seq, pb.ErrorCode_ERROR_CODE_SERVER_BUSY, "server busy, try again"))
	}
}

func (s *session) fail(ctx context.Context, seq uint32, err error) {
	code, msg, known := appErrorToPB(err)
	if !known {
		s.log.ErrorContext(ctx, "request failed", "err", err)
	}
	s.reply(errorMsg(seq, code, msg))
}

func (s *session) leave() {
	if s.state != stateInWorld {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), leaveTimeout)
	defer cancel()
	if err := s.gw.play.LeaveWorld(ctx, s.pres); err != nil {
		s.log.Error("leave world failed", "err", err)
	}
	s.state = stateAuthenticated
}

func clientIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return remoteAddr
	}
	return host
}

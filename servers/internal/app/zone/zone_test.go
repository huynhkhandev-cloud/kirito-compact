package zone

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"kirito/servers/internal/domain/character"
	"kirito/servers/internal/domain/world"
)

var testMap = world.MapDef{ID: 1, Name: "T", Width: 1000, Height: 500, Spawn: world.Vec2{X: 100, Y: 100}, Zones: 2, Capacity: 2}

var testCfg = Config{TickHz: 20, BroadcastEvery: 2, InboxSize: 8, Speed: 240}

// fakeOutbox records events; when full is true Send reports a slow consumer.
type fakeOutbox struct {
	events []Event
	full   bool
}

func (f *fakeOutbox) Send(ev Event) bool {
	if f.full {
		return false
	}
	f.events = append(f.events, ev)
	return true
}

func (f *fakeOutbox) last() Event { return f.events[len(f.events)-1] }

func char(name string, pos world.Vec2) character.Character {
	return character.Character{Name: character.Name(name), Race: character.RaceHuman, MapID: 1, Pos: pos}
}

// join applies a join command synchronously (no goroutine).
func join(t *testing.T, z *Zone, sid SessionID, c character.Character, out Outbox) (EntityID, error) {
	t.Helper()
	reply := make(chan joinResult, 1)
	joinCmd{sid: sid, char: c, out: out, reply: reply}.apply(z)
	r := <-reply
	return r.id, r.err
}

func TestJoinSendsSnapshotAndSpawn(t *testing.T) {
	z := New(testMap, 1, testCfg)
	a, b := &fakeOutbox{}, &fakeOutbox{}
	idA, err := join(t, z, 1, char("Alpha", world.Vec2{X: 10, Y: 10}), a)
	if err != nil {
		t.Fatal(err)
	}
	idB, _ := join(t, z, 2, char("Bravo", world.Vec2{X: 5000, Y: 5000}), b)

	snapB, ok := b.events[0].(Snapshot)
	if !ok || snapB.SelfID != idB || len(snapB.Entities) != 2 || snapB.Zone != 1 {
		t.Fatalf("bad snapshot: %+v", b.events[0])
	}
	if snapB.Entities[1].Pos != testMap.Spawn {
		t.Errorf("out-of-bounds position not reset to spawn: %v", snapB.Entities[1].Pos)
	}
	if sp, ok := a.last().(Spawned); !ok || sp.Entity.ID != idB || sp.Entity.Name != "Bravo" {
		t.Errorf("A did not get Spawned(B): %+v", a.last())
	}
	if idA == idB || z.Population() != 2 {
		t.Errorf("ids %d %d pop %d", idA, idB, z.Population())
	}
}

func TestJoinWrongMapUsesSpawn(t *testing.T) {
	z := New(testMap, 1, testCfg)
	out := &fakeOutbox{}
	c := char("Alpha", world.Vec2{X: 10, Y: 10})
	c.MapID = 9
	_, _ = join(t, z, 1, c, out)
	if got := out.events[0].(Snapshot).Entities[0].Pos; got != testMap.Spawn {
		t.Errorf("pos = %v, want spawn", got)
	}
}

func TestJoinFullAndDuplicate(t *testing.T) {
	z := New(testMap, 1, testCfg)
	_, _ = join(t, z, 1, char("Alpha", world.Vec2{}), &fakeOutbox{})
	if _, err := join(t, z, 1, char("Alpha", world.Vec2{}), &fakeOutbox{}); !errors.Is(err, ErrBusy) {
		t.Errorf("duplicate join err = %v", err)
	}
	_, _ = join(t, z, 2, char("Bravo", world.Vec2{}), &fakeOutbox{})
	if _, err := join(t, z, 3, char("Charlie", world.Vec2{}), &fakeOutbox{}); !errors.Is(err, ErrZoneFull) {
		t.Errorf("full join err = %v", err)
	}
	if z.HasRoom() {
		t.Error("HasRoom on full zone")
	}
}

func TestMoveStepAndDelta(t *testing.T) {
	z := New(testMap, 1, testCfg)
	a, b := &fakeOutbox{}, &fakeOutbox{}
	idA, _ := join(t, z, 1, char("Alpha", world.Vec2{X: 100, Y: 100}), a)
	_, _ = join(t, z, 2, char("Bravo", world.Vec2{X: 200, Y: 200}), b)

	moveCmd{sid: 1, seq: 1, dir: world.Dir{X: 127}}.apply(z)
	moveCmd{sid: 1, seq: 1, dir: world.Dir{X: -127}}.apply(z) // stale seq: ignored
	moveCmd{sid: 99, seq: 5, dir: world.Dir{X: 127}}.apply(z) // unknown session: ignored
	z.step()                                                  // tick 1: no broadcast
	nB := len(b.events)
	z.step() // tick 2: broadcast

	d, ok := b.events[nB].(Delta)
	if !ok || len(d.Entities) != 1 || d.Entities[0].ID != idA {
		t.Fatalf("bad delta for B: %+v", b.events[nB:])
	}
	if d.Entities[0].Pos != (world.Vec2{X: 124, Y: 100}) {
		t.Errorf("pos after 2 ticks = %v", d.Entities[0].Pos)
	}
	if da := a.last().(Delta); da.LastInputSeq != 1 {
		t.Errorf("A last_input_seq = %d", da.LastInputSeq)
	}
	if d.LastInputSeq != 0 {
		t.Errorf("B last_input_seq = %d", d.LastInputSeq)
	}

	// Stop: the stop input is acknowledged once, then no further deltas.
	moveCmd{sid: 1, seq: 2, dir: world.Dir{}}.apply(z)
	z.step()
	z.step()
	if da := a.last().(Delta); da.LastInputSeq != 2 {
		t.Errorf("stop not acknowledged: last_input_seq = %d", da.LastInputSeq)
	}
	n := len(b.events)
	z.step()
	z.step()
	if len(b.events) != n {
		t.Errorf("delta sent while idle: %+v", b.events[n:])
	}
}

func TestLeaveReturnsPositionAndDespawns(t *testing.T) {
	z := New(testMap, 1, testCfg)
	a, b := &fakeOutbox{}, &fakeOutbox{}
	idA, _ := join(t, z, 1, char("Alpha", world.Vec2{X: 100, Y: 100}), a)
	_, _ = join(t, z, 2, char("Bravo", world.Vec2{X: 200, Y: 200}), b)

	reply := make(chan leaveResult, 1)
	leaveCmd{sid: 1, reply: reply}.apply(z)
	r := <-reply
	if r.err != nil || r.pos != (world.Vec2{X: 100, Y: 100}) {
		t.Errorf("leave = %+v", r)
	}
	if dp, ok := b.last().(Despawned); !ok || dp.ID != idA {
		t.Errorf("B did not get Despawned: %+v", b.last())
	}
	leaveCmd{sid: 1, reply: reply}.apply(z)
	if r := <-reply; !errors.Is(r.err, ErrNotInZone) {
		t.Errorf("second leave err = %v", r.err)
	}
}

func TestSlowConsumerIsDropped(t *testing.T) {
	z := New(testMap, 1, testCfg)
	a, b := &fakeOutbox{}, &fakeOutbox{}
	_, _ = join(t, z, 1, char("Alpha", world.Vec2{X: 100, Y: 100}), a)
	idB, _ := join(t, z, 2, char("Bravo", world.Vec2{X: 200, Y: 200}), b)
	b.full = true
	moveCmd{sid: 1, seq: 1, dir: world.Dir{X: 127}}.apply(z)
	z.step()
	z.step()
	if z.Population() != 1 {
		t.Fatalf("slow consumer not dropped, pop=%d", z.Population())
	}
	if dp, ok := a.last().(Despawned); !ok || dp.ID != idB {
		t.Errorf("A did not get Despawned(B): %+v", a.last())
	}
}

func TestSnapshotFailureRemovesJoiner(t *testing.T) {
	z := New(testMap, 1, testCfg)
	_, _ = join(t, z, 1, char("Alpha", world.Vec2{}), &fakeOutbox{full: true})
	if z.Population() != 0 {
		t.Errorf("pop = %d", z.Population())
	}
}

func TestRunLifecycle(t *testing.T) {
	z := New(testMap, 1, testCfg)
	ctx, cancel := context.WithCancel(context.Background())
	go z.Run(ctx)

	out := &fakeOutbox{}
	if _, err := z.Join(ctx, 1, char("Alpha", world.Vec2{X: 100, Y: 100}), out); err != nil {
		t.Fatal(err)
	}
	if err := z.Move(1, 1, world.Dir{X: 127}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond) // let a few real ticks run
	pos, err := z.Leave(ctx, 1)
	if err != nil || pos.X <= 100 {
		t.Fatalf("leave = %v, %v", pos, err)
	}
	cancel()
	<-z.done
	if err := z.Move(1, 2, world.Dir{}); !errors.Is(err, ErrStopped) {
		t.Errorf("move after stop err = %v", err)
	}
	if _, err := z.Join(context.Background(), 2, char("B", world.Vec2{}), out); !errors.Is(err, ErrStopped) {
		t.Errorf("join after stop err = %v", err)
	}
	if _, err := z.Leave(context.Background(), 2); !errors.Is(err, ErrStopped) {
		t.Errorf("leave after stop err = %v", err)
	}
}

func TestSubmitBusyWhenInboxFull(t *testing.T) {
	z := New(testMap, 1, Config{TickHz: 20, BroadcastEvery: 2, InboxSize: 1, Speed: 240})
	if err := z.Move(1, 1, world.Dir{}); err != nil {
		t.Fatal(err)
	}
	if err := z.Move(1, 2, world.Dir{}); !errors.Is(err, ErrBusy) {
		t.Errorf("err = %v, want ErrBusy", err)
	}
}

func TestJoinLeaveContextCancelled(t *testing.T) {
	z := New(testMap, 1, testCfg) // not running: replies never arrive
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := z.Join(ctx, 1, char("A", world.Vec2{}), &fakeOutbox{}); !errors.Is(err, context.Canceled) {
		t.Errorf("join err = %v", err)
	}
	if _, err := z.Leave(ctx, 1); !errors.Is(err, context.Canceled) {
		t.Errorf("leave err = %v", err)
	}
}

func TestRegistryJoin(t *testing.T) {
	r := NewRegistry([]world.MapDef{testMap}, testCfg)
	ctx, cancel := context.WithCancel(context.Background())
	r.Start(ctx)
	t.Cleanup(func() { cancel(); r.Wait() })
	if _, ok := r.Map(1); !ok {
		t.Fatal("map 1 missing")
	}
	ch := char("Player", world.Vec2{})
	if _, _, err := r.Join(ctx, 42, 1, ch, &fakeOutbox{}); !errors.Is(err, ErrUnknownMap) {
		t.Fatalf("unknown map: %v", err)
	}
	for i, index := range []int{1, 1, 2, 2} {
		z, _, err := r.Join(ctx, 1, SessionID(i+1), ch, &fakeOutbox{})
		if err != nil || z.MapID() != 1 || z.Index() != index {
			t.Fatalf("join %d: zone %v, err %v", i, z, err)
		}
	}
	if _, _, err := r.Join(ctx, 1, 5, ch, &fakeOutbox{}); !errors.Is(err, ErrZoneFull) {
		t.Fatalf("full map: %v", err)
	}
}

func TestCancelledQueuedJoinDoesNotSpawn(t *testing.T) {
	z := New(testMap, 1, testCfg)
	ctx, cancel := context.WithCancel(t.Context())
	out := &fakeOutbox{}
	done := make(chan error, 1)
	go func() {
		_, err := z.Join(ctx, 1, char("Alpha", world.Vec2{}), out)
		done <- err
	}()
	cmd := <-z.inbox
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	cmd.apply(z)
	if z.Population() != 0 || len(out.events) != 0 {
		t.Fatal("cancelled join spawned an entity")
	}
}

func TestLeaveWaitsForFullQueue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := testCfg
		cfg.InboxSize = 1
		z := New(testMap, 1, cfg)
		pos := world.Vec2{X: 20, Y: 30}
		if _, err := join(t, z, 1, char("Alpha", pos), &fakeOutbox{}); err != nil {
			t.Fatal(err)
		}
		if err := z.Move(1, 1, world.Dir{}); err != nil {
			t.Fatal(err)
		}
		done := make(chan leaveResult, 1)
		go func() {
			final, err := z.Leave(t.Context(), 1)
			done <- leaveResult{pos: final, err: err}
		}()
		synctest.Wait()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go z.Run(ctx)
		if r := <-done; r.err != nil || r.pos != pos || z.Population() != 0 {
			t.Fatalf("leave with full queue: %+v, population %d", r, z.Population())
		}
	})
}

func TestRegistryRetriesLastSlotRace(t *testing.T) {
	def := testMap
	def.Capacity = 1
	r := NewRegistry([]world.MapDef{def}, testCfg)
	first, second := r.zones[def.ID][0], r.zones[def.ID][1]
	ch := char("Player", world.Vec2{})
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	go second.Run(ctx)
	done := make(chan error, 1)
	go func() {
		z, _, err := r.Join(ctx, def.ID, 2, ch, &fakeOutbox{})
		if err == nil && z != second {
			err = errors.New("expected the second zone")
		}
		done <- err
	}()
	pending := <-first.inbox
	if _, err := join(t, first, 1, ch, &fakeOutbox{}); err != nil {
		t.Fatal(err)
	}
	pending.apply(first)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

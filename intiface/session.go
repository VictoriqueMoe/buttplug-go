// Package intiface connects to Intiface Central and finds toys.
package intiface

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"log/slog"
	"maps"
	"reflect"
	"slices"
	"sync"
	"time"

	"github.com/VictoriqueMoe/buttplug-go/internal/wire"
	"github.com/VictoriqueMoe/buttplug-go/toy"
)

type (
	// Session is a connection to Intiface. Ended closes when it is lost or closed.
	Session struct {
		Server  string
		Ended   <-chan struct{}
		conn    *wire.Conn
		looking wire.Gate
		mu      sync.Mutex
		members map[uint32]member
		changed chan struct{}
		search  *search
		owed    bool
	}

	member struct {
		keeper toy.Keeper
		info   wire.Toy
		leave  context.CancelCauseFunc
	}

	search struct {
		started bool
		lookers int
		over    chan struct{}
	}
)

const protocolVersion = 4

// Dial connects to Intiface. The app name is shown in Intiface.
func Dial(ctx context.Context, url, app string) (*Session, error) {
	conn, err := wire.Dial(ctx, url)
	if err != nil {
		return nil, err
	}

	session := newSession(conn)
	conn.Listen(session.hear)

	if err := session.introduce(ctx, app); err != nil {
		session.Close()
		return nil, fmt.Errorf("introduce the app to Intiface: %w", err)
	}

	return session, nil
}

func newSession(conn *wire.Conn) *Session {
	return &Session{
		Ended:   conn.Life.Done(),
		conn:    conn,
		looking: make(wire.Gate, 1),
		changed: make(chan struct{}),
	}
}

// Toys returns the toys connected right now.
func (s *Session) Toys() []*toy.Toy {
	toys, _ := s.present()

	return toys
}

// Arrivals gives you every toy as it connects, without scanning.
func (s *Session) Arrivals(ctx context.Context) iter.Seq2[*toy.Toy, error] {
	return func(yield func(*toy.Toy, error) bool) {
		s.follow(ctx, nil, yield)
	}
}

// Discover scans for toys and gives you each one as it connects.
func (s *Session) Discover(ctx context.Context) iter.Seq2[*toy.Toy, error] {
	return func(yield func(*toy.Toy, error) bool) {
		current, err := s.look(ctx)
		if err != nil {
			yield(nil, fmt.Errorf("look for toys: %w", err))
			return
		}
		defer s.stopLooking(current)

		s.follow(ctx, current.over, yield)
	}
}

// Await waits for a toy to connect, scanning if needed. Use its model or nickname.
func (s *Session) Await(ctx context.Context, name string) (*toy.Toy, error) {
	called := func(found *toy.Toy) bool {
		return found.Model == name || found.Nickname() == name
	}

	already := s.Toys()
	if i := slices.IndexFunc(already, called); i >= 0 {
		return already[i], nil
	}

	current, err := s.look(ctx)
	if err != nil {
		return nil, fmt.Errorf("look for %s: %w", name, err)
	}
	defer s.stopLooking(current)

	for {
		toys, changed := s.present()
		if i := slices.IndexFunc(toys, called); i >= 0 {
			return toys[i], nil
		}

		select {
		case <-changed:
		case <-ctx.Done():
			return nil, fmt.Errorf("%s did not connect: %w", name, context.Cause(ctx))
		case <-s.conn.Life.Done():
			return nil, context.Cause(s.conn.Life)
		}
	}
}

// Halt stops every toy. Pass toy.Movement or toy.Sensing to stop only one of them.
func (s *Session) Halt(ctx context.Context, kinds ...toy.Kind) error {
	inputs, outputs := wire.Scope(kinds)

	_, err := s.conn.Ask(ctx, func(id uint32) wire.Request {
		return wire.Request{StopCmd: &wire.Halt{ID: id, Inputs: inputs, Outputs: outputs}}
	})

	if inputs {
		s.mu.Lock()
		defer s.mu.Unlock()

		for _, present := range s.members {
			present.keeper.Silence()
		}
	}

	return err
}

// Close disconnects from Intiface, which stops every toy.
// If the connection was already lost, it returns the reason.
func (s *Session) Close() error {
	s.conn.End(ErrClosed)
	err := s.conn.Close()

	if cause := context.Cause(s.conn.Life); !errors.Is(cause, ErrClosed) {
		return cause
	}

	return err
}

func (s *Session) introduce(ctx context.Context, app string) error {
	answers, err := s.conn.Ask(ctx, func(id uint32) wire.Request {
		return wire.Request{RequestServerInfo: &wire.Introduction{ID: id, ClientName: app, ProtocolVersionMajor: protocolVersion}}
	})
	if err != nil {
		return err
	}

	info := answers[0].ServerInfo
	if info == nil {
		return wire.ErrWrongReply
	}
	if info.ProtocolVersionMajor != protocolVersion {
		return fmt.Errorf("%w, it offers version %d", ErrVersion, info.ProtocolVersionMajor)
	}

	s.Server = info.ServerName
	if info.MaxPingTime > 0 {
		s.conn.KeepAlive(time.Duration(info.MaxPingTime) * time.Millisecond / 2)
	}

	_, err = s.conn.Ask(ctx, func(id uint32) wire.Request {
		return wire.Request{RequestDeviceList: &wire.Header{ID: id}}
	})

	return err
}

func (s *Session) hear(got wire.Reply) {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch {
	case got.DeviceList != nil:
		s.meet(got.DeviceList.Devices)
	case got.InputReading != nil && got.InputReading.ID == 0:
		if owner, ok := s.members[got.InputReading.DeviceIndex]; ok {
			owner.keeper.Hear(*got.InputReading)
		}
	case got.ScanningFinished != nil && s.owed:
		s.owed = false
	case got.ScanningFinished != nil && s.search != nil:
		close(s.search.over)
		s.search = nil
	}
}

func (s *Session) meet(infos map[uint32]wire.Toy) {
	members := make(map[uint32]member, len(infos))
	for index, info := range infos {
		for _, feature := range info.DeviceFeatures {
			for _, input := range feature.Input {
				if input != nil {
					slices.Sort(input.Command)
				}
			}
		}

		known, ok := s.members[index]
		if ok && known.info.DeviceName == info.DeviceName && reflect.DeepEqual(known.info.DeviceFeatures, info.DeviceFeatures) {
			known.keeper.Refresh(info)
			members[index] = known
			delete(s.members, index)
			continue
		}

		presence, leave := context.WithCancelCause(s.conn.Life)
		members[index] = member{keeper: toy.New(presence, s.conn, info), info: info, leave: leave}
	}

	for _, gone := range s.members {
		gone.leave(toy.ErrGone)
	}
	s.members = members

	close(s.changed)
	s.changed = make(chan struct{})
}

func (s *Session) present() ([]*toy.Toy, <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.conn.Life.Err() != nil {
		return nil, s.changed
	}

	toys := make([]*toy.Toy, 0, len(s.members))
	for _, index := range slices.Sorted(maps.Keys(s.members)) {
		toys = append(toys, s.members[index].keeper.Toy)
	}

	return toys, s.changed
}

func (s *Session) follow(ctx context.Context, over <-chan struct{}, yield func(*toy.Toy, error) bool) {
	var met []*toy.Toy

	for done := false; ; {
		toys, changed := s.present()
		for _, found := range toys {
			if slices.Contains(met, found) {
				continue
			}
			if !yield(found, nil) {
				return
			}
		}
		met = toys

		if done {
			return
		}

		select {
		case <-changed:
		case <-over:
			done = true
		case <-ctx.Done():
			return
		case <-s.conn.Life.Done():
			yield(nil, context.Cause(s.conn.Life))
			return
		}
	}
}

func (s *Session) look(ctx context.Context) (*search, error) {
	if err := s.looking.Enter(ctx); err != nil {
		return nil, err
	}
	defer s.looking.Leave()

	s.mu.Lock()
	current := s.search
	fresh := current == nil || !current.started
	if fresh {
		current = &search{over: make(chan struct{})}
		s.search = current
	}
	current.lookers++
	s.mu.Unlock()

	if !fresh {
		return current, nil
	}

	_, err := s.conn.Ask(ctx, func(id uint32) wire.Request {
		return wire.Request{StartScanning: &wire.Header{ID: id}}
	})
	if err != nil {
		s.stopLooking(current)
		return nil, err
	}

	s.mu.Lock()
	current.started = true
	s.mu.Unlock()

	return current, nil
}

func (s *Session) stopLooking(current *search) {
	s.mu.Lock()
	current.lookers--
	last := current.lookers == 0
	s.mu.Unlock()

	if last {
		go s.stopScanning(current)
	}
}

func (s *Session) stopScanning(finished *search) {
	if s.looking.Enter(s.conn.Life) != nil {
		return
	}
	defer s.looking.Leave()

	s.mu.Lock()
	wanted := finished.lookers > 0 || s.search != finished
	if !wanted {
		s.search = nil
		s.owed = s.owed || finished.started
	}
	s.mu.Unlock()

	if wanted {
		return
	}

	_, err := s.conn.Ask(s.conn.Life, func(id uint32) wire.Request {
		return wire.Request{StopScanning: &wire.Header{ID: id}}
	})
	if err != nil && s.conn.Life.Err() == nil {
		s.mu.Lock()
		s.owed = false
		s.mu.Unlock()

		slog.Warn("Intiface could not stop scanning", "error", err)
	}
}

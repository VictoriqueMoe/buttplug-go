package toy

import (
	"context"
	"fmt"
	"iter"
	"log/slog"
	"sync"

	"github.com/VictoriqueMoe/buttplug-go/internal/wire"
)

type (
	// Sense is something a sensor can report.
	Sense string

	// Sensor is one sensor on a toy.
	Sensor struct {
		Sense    Sense
		Label    string
		Readable bool
		Live     bool
		part
		span
		subscribing wire.Gate
		mu          sync.Mutex
		watchers    map[*watcher]struct{}
	}

	watcher struct {
		queue  []int64
		ready  chan struct{}
		hushed chan struct{}
	}
)

const (
	Battery  Sense = "Battery"
	Signal   Sense = "Rssi"
	Pressure Sense = "Pressure"
	Button   Sense = "Button"

	read        = "Read"
	subscribe   = "Subscribe"
	unsubscribe = "Unsubscribe"
)

var senses = []Sense{Battery, Signal, Pressure, Button}

func newWatcher() *watcher {
	return &watcher{
		ready:  make(chan struct{}, 1),
		hushed: make(chan struct{}),
	}
}

func (w *watcher) ended() bool {
	select {
	case <-w.hushed:
		return true
	default:
		return false
	}
}

// Read takes one reading.
func (s *Sensor) Read(ctx context.Context) (int64, error) {
	if !s.Readable {
		return 0, fmt.Errorf("%s, %s: %w", s.toy.Model, s.Sense, ErrNotReadable)
	}

	answers, err := s.query(ctx, read)
	if err != nil {
		return 0, err
	}
	if answers[0].InputReading == nil {
		return 0, wire.ErrWrongReply
	}

	level := answers[0].InputReading.Reading[string(s.Sense)]
	if level == nil {
		return 0, wire.ErrWrongReply
	}

	return level.Value, nil
}

// Watch gives you each new reading until you leave the loop.
func (s *Sensor) Watch(ctx context.Context) iter.Seq2[int64, error] {
	return func(yield func(int64, error) bool) {
		if !s.Live {
			yield(0, fmt.Errorf("%s, %s: %w", s.toy.Model, s.Sense, ErrNotLive))
			return
		}

		joined, err := s.join(ctx)
		if err != nil {
			yield(0, err)
			return
		}
		defer s.leave(joined)

		s.relay(ctx, joined, yield)
	}
}

func (s *Sensor) relay(ctx context.Context, joined *watcher, yield func(int64, error) bool) {
	for {
		select {
		case <-joined.ready:
		case <-joined.hushed:
		case <-s.toy.presence.Done():
		case <-ctx.Done():
		}

		for _, value := range s.take(joined) {
			if ctx.Err() != nil || joined.ended() {
				break
			}
			if !yield(value, nil) {
				return
			}
		}

		if ctx.Err() != nil {
			return
		}
		if s.toy.presence.Err() != nil {
			yield(0, fmt.Errorf("%s: %w", s.toy.Model, context.Cause(s.toy.presence)))
			return
		}
		if joined.ended() {
			return
		}
	}
}

func (s *Sensor) query(ctx context.Context, command string) ([]wire.Reply, error) {
	return s.toy.ask(ctx, func(id uint32) wire.Request {
		return wire.Request{InputCmd: &wire.Query{
			ID:           id,
			DeviceIndex:  s.toy.Slot,
			FeatureIndex: s.Feature,
			Type:         string(s.Sense),
			Command:      command,
		}}
	})
}

func (s *Sensor) join(ctx context.Context) (*watcher, error) {
	if err := s.subscribing.Enter(ctx); err != nil {
		return nil, err
	}
	defer s.subscribing.Leave()

	joined := newWatcher()

	s.mu.Lock()
	first := len(s.watchers) == 0
	s.watchers[joined] = struct{}{}
	s.mu.Unlock()

	if !first {
		return joined, nil
	}

	if _, err := s.query(ctx, subscribe); err != nil {
		s.leave(joined)
		return nil, err
	}

	return joined, nil
}

func (s *Sensor) leave(leaving *watcher) {
	s.mu.Lock()
	delete(s.watchers, leaving)
	last := len(s.watchers) == 0
	s.mu.Unlock()

	if last {
		go s.unsubscribe(leaving)
	}
}

func (s *Sensor) unsubscribe(last *watcher) {
	presence := s.toy.presence
	if s.subscribing.Enter(presence) != nil {
		return
	}
	defer s.subscribing.Leave()

	s.mu.Lock()
	wanted := len(s.watchers) > 0
	s.mu.Unlock()

	if wanted {
		return
	}

	_, err := s.query(presence, unsubscribe)
	if err != nil && presence.Err() == nil && !last.ended() {
		slog.Warn("a live sensor could not be turned off", "toy", s.toy.Model, "sensor", s.Sense, "error", err)
	}
}

func (s *Sensor) hear(value int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for listener := range s.watchers {
		listener.queue = append(listener.queue, value)

		select {
		case listener.ready <- struct{}{}:
		default:
		}
	}
}

func (s *Sensor) take(from *watcher) []int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	queue := from.queue
	from.queue = nil

	return queue
}

func (s *Sensor) silence() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for listener := range s.watchers {
		close(listener.hushed)
	}
	clear(s.watchers)
}

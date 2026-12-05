package wire

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/coder/websocket"
)

type (
	Conn struct {
		Life    context.Context
		End     context.CancelCauseFunc
		socket  *websocket.Conn
		hear    func(Reply)
		loops   sync.WaitGroup
		writing Gate
		mu      sync.Mutex
		lastID  uint32
		waiting map[uint32]chan Reply
	}
)

const largestMessage = 4 << 20

func Dial(ctx context.Context, url string) (*Conn, error) {
	socket, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		return nil, fmt.Errorf("reach Intiface at %s: %w", url, err)
	}
	socket.SetReadLimit(largestMessage)

	return New(socket), nil
}

func New(socket *websocket.Conn) *Conn {
	life, end := context.WithCancelCause(context.Background())

	return &Conn{
		Life:    life,
		End:     end,
		socket:  socket,
		writing: make(Gate, 1),
		waiting: make(map[uint32]chan Reply),
	}
}

func (c *Conn) Listen(hear func(Reply)) {
	c.hear = hear
	c.loops.Go(c.listen)
}

func (c *Conn) KeepAlive(every time.Duration) {
	c.loops.Go(func() {
		beat := time.Tick(every)

		for {
			select {
			case <-c.Life.Done():
				return
			case <-beat:
				c.loops.Go(c.ping)
			}
		}
	})
}

func (c *Conn) Ask(ctx context.Context, composes ...func(id uint32) Request) ([]Reply, error) {
	if ctx.Err() != nil {
		return nil, context.Cause(ctx)
	}

	ids := make([]uint32, len(composes))
	answers := make([]chan Reply, len(composes))
	requests := make([]Request, len(composes))
	for i, compose := range composes {
		answers[i] = make(chan Reply, 1)
		ids[i] = c.claim(answers[i])
		requests[i] = compose(ids[i])
	}
	defer c.forget(ids)

	if err := c.send(ctx, requests); err != nil {
		return nil, cmp.Or(context.Cause(ctx), context.Cause(c.Life), err)
	}

	var errs []error
	replies := make([]Reply, len(answers))
	for i, answer := range answers {
		got, err := c.receive(ctx, answer)
		if err != nil {
			return nil, err
		}
		if got.Error != nil {
			errs = append(errs, got.Error.Refusal)
			continue
		}
		replies[i] = got
	}

	return replies, errors.Join(errs...)
}

func (c *Conn) Close() error {
	err := c.write(context.Background(), []Request{{Disconnect: &Header{ID: c.claim(nil)}}})
	_ = c.socket.Close(websocket.StatusNormalClosure, "")
	c.loops.Wait()

	if err != nil && !errors.Is(err, net.ErrClosed) {
		return fmt.Errorf("disconnect from Intiface: %w", err)
	}

	return nil
}

func (c *Conn) ping() {
	_, err := c.Ask(c.Life, func(id uint32) Request {
		return Request{Ping: &Header{ID: id}}
	})
	if err != nil {
		c.fail(fmt.Errorf("keep the session alive: %w", err))
	}
}

func (c *Conn) fail(cause error) {
	if c.Life.Err() != nil {
		return
	}

	c.End(cause)
	_ = c.socket.CloseNow()
}

func (c *Conn) claim(answer chan Reply) uint32 {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.lastID = max(c.lastID+1, 1)
	if answer != nil {
		c.waiting[c.lastID] = answer
	}

	return c.lastID
}

func (c *Conn) forget(ids []uint32) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, id := range ids {
		delete(c.waiting, id)
	}
}

func (c *Conn) send(ctx context.Context, requests []Request) error {
	if err := c.writing.Enter(ctx); err != nil {
		return err
	}

	sent := make(chan error, 1)
	go func() {
		defer c.writing.Leave()
		sent <- c.write(c.Life, requests)
	}()

	select {
	case err := <-sent:
		return err
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

func (c *Conn) write(ctx context.Context, requests []Request) error {
	data, err := json.Marshal(requests)
	if err != nil {
		return fmt.Errorf("write the message: %w", err)
	}

	if err := c.socket.Write(ctx, websocket.MessageText, data); err != nil {
		return fmt.Errorf("send to Intiface: %w", err)
	}

	return nil
}

func (c *Conn) receive(ctx context.Context, answer <-chan Reply) (Reply, error) {
	select {
	case got := <-answer:
		return got, nil
	case <-ctx.Done():
	case <-c.Life.Done():
	}

	select {
	case got := <-answer:
		return got, nil
	default:
		return Reply{}, cmp.Or(context.Cause(ctx), context.Cause(c.Life))
	}
}

func (c *Conn) listen() {
	for {
		_, data, err := c.socket.Read(context.Background())
		if err != nil {
			c.fail(fmt.Errorf("lost the connection to Intiface: %w", err))
			return
		}

		if err := c.handle(data); err != nil {
			c.fail(err)
			return
		}
	}
}

func (c *Conn) handle(data []byte) error {
	var replies []Reply
	if err := json.Unmarshal(data, &replies); err != nil {
		return fmt.Errorf("read a message from Intiface: %w", err)
	}

	for _, got := range replies {
		c.hear(got)

		id := got.id()
		if id == 0 && got.Error != nil {
			return got.Error.Refusal
		}

		c.mu.Lock()
		answer := c.waiting[id]
		delete(c.waiting, id)
		c.mu.Unlock()

		if answer != nil {
			answer <- got
		}
	}

	return nil
}

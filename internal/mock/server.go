package mock

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

type (
	Intiface interface {
		Answer(request Request) []string
	}

	Request struct {
		Name   string
		ID     any
		Fields map[string]any
		Body   string
		Frame  int
	}

	Server struct {
		URL      string
		Gone     chan struct{}
		intiface Intiface
		news     chan struct{}
		mu       sync.Mutex
		conn     *websocket.Conn
		seen     []Request
		next     int
	}
)

const patience = 3 * time.Second

func Start(t *testing.T, intiface Intiface) *Server {
	t.Helper()

	server := &Server{
		Gone:     make(chan struct{}),
		intiface: intiface,
		news:     make(chan struct{}, 1),
	}

	host := httptest.NewServer(http.HandlerFunc(server.serve))
	t.Cleanup(host.Close)
	server.URL = "ws" + strings.TrimPrefix(host.URL, "http")

	return server
}

func Wait(t *testing.T, done <-chan struct{}, what string) {
	t.Helper()

	select {
	case <-done:
	case <-time.After(patience):
		t.Fatalf("%s never happened", what)
	}
}

func (s *Server) Push(message string) {
	s.mu.Lock()
	conn := s.conn
	s.mu.Unlock()

	_ = conn.Write(context.Background(), websocket.MessageText, []byte(message))
}

func (s *Server) Drop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.conn.CloseNow()
}

func (s *Server) Wants(t *testing.T, name string) Request {
	t.Helper()

	late := time.After(patience)
	for {
		s.mu.Lock()
		for s.next < len(s.seen) {
			got := s.seen[s.next]
			s.next++
			if got.Name == name {
				s.mu.Unlock()
				return got
			}
		}
		s.mu.Unlock()

		select {
		case <-s.news:
		case <-late:
			t.Fatalf("the library never sent %s", name)
		}
	}
}

func (s *Server) Count(name string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	total := 0
	for _, got := range s.seen {
		if got.Name == name {
			total++
		}
	}

	return total
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer close(s.Gone)

	s.mu.Lock()
	s.conn = conn
	s.mu.Unlock()

	for frame := 0; ; frame++ {
		_, data, err := conn.Read(context.Background())
		if err != nil {
			return
		}

		var messages []map[string]map[string]any
		if err := json.Unmarshal(data, &messages); err != nil {
			return
		}

		for _, message := range messages {
			for name, fields := range message {
				s.hear(name, fields, frame)
			}
		}
	}
}

func (s *Server) hear(name string, fields map[string]any, frame int) {
	request := Request{Name: name, ID: fields["Id"], Fields: fields, Frame: frame}
	delete(fields, "Id")

	body, err := json.Marshal(fields, json.Deterministic(true))
	if err != nil {
		return
	}
	request.Body = string(body)

	s.mu.Lock()
	s.seen = append(s.seen, request)
	s.mu.Unlock()

	select {
	case s.news <- struct{}{}:
	default:
	}

	for _, message := range s.intiface.Answer(request) {
		s.Push(message)
	}
}

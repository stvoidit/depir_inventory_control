package server

import (
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

var (
	_id         = []byte("id: ")
	_event      = []byte("event: ")
	_data       = []byte("data: ")
	_delim      = []byte("\n")
	_end        = []byte("\n\n")
	unstoppable = time.Time{}
)

// EventSSE - event message
type EventSSE struct {
	ID        string
	EventType string
	Data      string
}

type Flusher interface {
	Flush() error
}

// ClientSSE - event client
type ClientSSE struct {
	w       io.Writer
	flusher Flusher
}

func NewClientSSE(w http.ResponseWriter) (ClientSSE, error) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	rc := http.NewResponseController(w)
	if err := rc.SetWriteDeadline(unstoppable); err != nil {
		return ClientSSE{}, err
	}
	if _, err := w.Write([]byte("retry: 2000\n\n")); err != nil {
		return ClientSSE{}, err
	}
	if err := rc.Flush(); err != nil {
		return ClientSSE{}, err
	}
	return ClientSSE{w: w, flusher: rc}, nil
}

// Write - io.Writer
func (c ClientSSE) Write(b []byte) (int, error) { return c.w.Write(b) }

// Flush - http.flusher.Flush()
func (c ClientSSE) Flush() error { return c.flusher.Flush() }

// PoolSSE - pool of ClientSSE
type PoolSSE struct {
	pool map[ClientSSE]struct{}
	lock sync.Mutex
}

// Add - add ClientSSE
func (p *PoolSSE) Add(c ClientSSE) {
	p.lock.Lock()
	defer p.lock.Unlock()
	p.pool[c] = struct{}{}
}

// Del - delete ClientSSE
func (p *PoolSSE) Del(c ClientSSE) {
	p.lock.Lock()
	defer p.lock.Unlock()
	delete(p.pool, c)
}

// WriteMessage - write message to clients
func (p *PoolSSE) WriteMessage(m EventSSE) {
	p.lock.Lock()
	defer p.lock.Unlock()
	message := m.prepare()
	for client := range p.pool {
		go func(c ClientSSE) {
			if _, err := c.Write(message); err != nil {
				delete(p.pool, c)
				return
			}
			if err := c.Flush(); err != nil {
				delete(p.pool, c)
			}
		}(client)
	}
}

// Len - count of ClientSSE
func (p *PoolSSE) Len() int { return len(p.pool) }

// NewPoolSSE - new PoolSSE
func NewPoolSSE() *PoolSSE {
	return &PoolSSE{pool: make(map[ClientSSE]struct{})}
}

func (e *EventSSE) prepare() []byte {
	var buf = make([]byte, 0)
	for _, msgPart := range [][]byte{
		_id, []byte(e.ID), _delim,
		_event, []byte(e.EventType), _delim,
		_data, []byte(e.Data), _end,
	} {
		buf = append(buf, msgPart...)
	}
	return buf
}

func (e EventSSE) String() string {
	var sb strings.Builder
	sb.Write(e.prepare())
	return sb.String()
}

func ClientConnectionHandler(clientsPool *PoolSSE) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		client, err := NewClientSSE(w)
		if err != nil {
			log.Println("ERROR NewClientSSE:", err)
			return
		}
		clientsPool.Add(client)
		defer clientsPool.Del(client)
		<-ctx.Done()
	}
}

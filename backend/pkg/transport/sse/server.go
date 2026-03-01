package sse

import (
	"context"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// StreamID defines the data structure.
type StreamID string

// Event defines the data structure.
type Event struct {
	ID      []byte
	Data    []byte
	Event   []byte
	Retry   []byte
	Comment []byte
}

// Subscriber defines the data structure.
type Subscriber struct {
	URL *url.URL
}

// SubscriberFunction defines the data structure.
type SubscriberFunction func(streamID StreamID, sub *Subscriber)

// ServerOption defines the data structure.
type ServerOption func(*Server)

type subscriberConn struct {
	w       http.ResponseWriter
	flusher http.Flusher
	url     *url.URL
	ch      chan *Event
}

// Server defines the data structure.
type Server struct {
	network string
	address string
	path    string
	timeout time.Duration

	eventTTL     time.Duration
	autoStream   bool
	autoReplay   bool
	splitData    bool
	encodeBase64 bool

	subscribeFunc   SubscriberFunction
	unsubscribeFunc SubscriberFunction

	streamIDKey string

	mux      *http.ServeMux
	httpSrv  *http.Server
	listener net.Listener

	mu      sync.RWMutex
	streams map[StreamID]map[*subscriberConn]struct{}
	pending map[StreamID][]*Event
}

// NewServer creates a new instance.
func NewServer(opts ...ServerOption) *Server {
	s := &Server{
		network:     "tcp",
		address:     ":0",
		path:        "/",
		timeout:     time.Second,
		streamIDKey: "stream",
		mux:         http.NewServeMux(),
		streams:     make(map[StreamID]map[*subscriberConn]struct{}),
		pending:     make(map[StreamID][]*Event),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	s.mux.HandleFunc(s.path, s.serve)
	s.httpSrv = &http.Server{Handler: s.mux}
	return s
}

// Start implements the Start method.
func (s *Server) Start(ctx context.Context) error {
	if s.listener == nil {
		lis, err := net.Listen(s.network, s.address)
		if err != nil {
			return err
		}
		s.listener = lis
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = s.httpSrv.Shutdown(shutdownCtx)
	}()

	err := s.httpSrv.Serve(s.listener)
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}

// Stop implements the Stop method.
func (s *Server) Stop(ctx context.Context) error {
	if s == nil || s.httpSrv == nil {
		return nil
	}
	return s.httpSrv.Shutdown(ctx)
}

// Endpoint implements the Endpoint method.
func (s *Server) Endpoint() (*url.URL, error) {
	if s == nil || s.listener == nil {
		return nil, nil
	}
	addr := s.listener.Addr().String()
	if strings.HasPrefix(addr, ":") {
		addr = "127.0.0.1" + addr
	}
	return &url.URL{Scheme: "http", Host: addr, Path: s.path}, nil
}

// CreateStream implements the CreateStream method.
func (s *Server) CreateStream(streamID StreamID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.streams[streamID]; !ok {
		s.streams[streamID] = make(map[*subscriberConn]struct{})
	}
}

// Publish implements the Publish method.
func (s *Server) Publish(_ context.Context, streamID StreamID, event *Event) {
	if event == nil {
		return
	}
	cp := *event
	if s.encodeBase64 && len(cp.Data) > 0 {
		buf := make([]byte, base64.StdEncoding.EncodedLen(len(cp.Data)))
		base64.StdEncoding.Encode(buf, cp.Data)
		cp.Data = buf
	}

	s.mu.RLock()
	subs := s.streams[streamID]
	s.mu.RUnlock()

	if len(subs) == 0 {
		if s.autoReplay {
			s.mu.Lock()
			s.pending[streamID] = append(s.pending[streamID], &cp)
			if s.eventTTL > 0 {
				go s.expireEvents(streamID, s.eventTTL)
			}
			s.mu.Unlock()
		}
		return
	}

	for sub := range subs {
		select {
		case sub.ch <- &cp:
		default:
		}
	}
}

func (s *Server) expireEvents(streamID StreamID, ttl time.Duration) {
	time.Sleep(ttl)
	s.mu.Lock()
	delete(s.pending, streamID)
	s.mu.Unlock()
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	streamID := StreamID(r.URL.Query().Get(s.streamIDKey))
	if streamID == "" {
		if s.autoStream {
			streamID = StreamID(fmt.Sprintf("auto-%d", time.Now().UnixNano()))
		} else {
			http.Error(w, "missing stream id", http.StatusBadRequest)
			return
		}
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	sub := &subscriberConn{w: w, flusher: flusher, url: r.URL, ch: make(chan *Event, 64)}
	s.register(streamID, sub)
	defer s.unregister(streamID, sub)

	if s.autoReplay {
		s.mu.RLock()
		pending := append([]*Event{}, s.pending[streamID]...)
		s.mu.RUnlock()
		for _, ev := range pending {
			writeEvent(sub, ev, s.splitData)
		}
	}

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case ev := <-sub.ch:
			if ev == nil {
				continue
			}
			writeEvent(sub, ev, s.splitData)
		}
	}
}

func (s *Server) register(streamID StreamID, sub *subscriberConn) {
	s.mu.Lock()
	if _, ok := s.streams[streamID]; !ok {
		s.streams[streamID] = make(map[*subscriberConn]struct{})
	}
	s.streams[streamID][sub] = struct{}{}
	s.mu.Unlock()

	if s.subscribeFunc != nil {
		s.subscribeFunc(streamID, &Subscriber{URL: sub.url})
	}
}

func (s *Server) unregister(streamID StreamID, sub *subscriberConn) {
	s.mu.Lock()
	if m, ok := s.streams[streamID]; ok {
		delete(m, sub)
		if len(m) == 0 {
			delete(s.streams, streamID)
		}
	}
	s.mu.Unlock()

	if s.unsubscribeFunc != nil {
		s.unsubscribeFunc(streamID, &Subscriber{URL: sub.url})
	}
}

func writeEvent(sub *subscriberConn, ev *Event, split bool) {
	if len(ev.Comment) > 0 {
		_, _ = fmt.Fprintf(sub.w, ": %s\n", ev.Comment)
	}
	if len(ev.ID) > 0 {
		_, _ = fmt.Fprintf(sub.w, "id: %s\n", ev.ID)
	}
	if len(ev.Event) > 0 {
		_, _ = fmt.Fprintf(sub.w, "event: %s\n", ev.Event)
	}
	if len(ev.Retry) > 0 {
		_, _ = fmt.Fprintf(sub.w, "retry: %s\n", ev.Retry)
	}

	if len(ev.Data) > 0 {
		if split {
			for _, line := range strings.Split(string(ev.Data), "\n") {
				_, _ = fmt.Fprintf(sub.w, "data: %s\n", line)
			}
		} else {
			_, _ = fmt.Fprintf(sub.w, "data: %s\n", ev.Data)
		}
	}

	_, _ = fmt.Fprint(sub.w, "\n")
	sub.flusher.Flush()
}

// WithNetwork provides functionality for WithNetwork.
func WithNetwork(network string) ServerOption {
	return func(s *Server) { s.network = network }
}

// WithAddress provides functionality for WithAddress.
func WithAddress(addr string) ServerOption {
	return func(s *Server) { s.address = addr }
}

// WithPath provides functionality for WithPath.
func WithPath(path string) ServerOption {
	return func(s *Server) {
		if path == "" {
			path = "/"
		}
		s.path = path
	}
}

// WithTimeout provides functionality for WithTimeout.
func WithTimeout(timeout time.Duration) ServerOption {
	return func(s *Server) { s.timeout = timeout }
}

// WithCodec provides functionality for WithCodec.
func WithCodec(_ string) ServerOption {
	return func(_ *Server) {}
}

// WithEncodeBase64 provides functionality for WithEncodeBase64.
func WithEncodeBase64(enable bool) ServerOption {
	return func(s *Server) { s.encodeBase64 = enable }
}

// WithAutoStream provides functionality for WithAutoStream.
func WithAutoStream(enable bool) ServerOption {
	return func(s *Server) { s.autoStream = enable }
}

// WithAutoReply provides functionality for WithAutoReply.
func WithAutoReply(enable bool) ServerOption {
	return func(s *Server) { s.autoReplay = enable }
}

// WithSplitData provides functionality for WithSplitData.
func WithSplitData(enable bool) ServerOption {
	return func(s *Server) { s.splitData = enable }
}

// WithSubscriberFunction provides functionality for WithSubscriberFunction.
func WithSubscriberFunction(sub SubscriberFunction) ServerOption {
	return func(s *Server) { s.subscribeFunc = sub }
}

// WithUnSubscriberFunction provides functionality for WithUnSubscriberFunction.
func WithUnSubscriberFunction(unsub SubscriberFunction) ServerOption {
	return func(s *Server) { s.unsubscribeFunc = unsub }
}

// WithEventTTL provides functionality for WithEventTTL.
func WithEventTTL(timeout time.Duration) ServerOption {
	return func(s *Server) { s.eventTTL = timeout }
}

// WithStreamIdKey provides functionality for WithStreamIdKey.
func WithStreamIdKey(key string) ServerOption {
	return func(s *Server) {
		if key != "" {
			s.streamIDKey = key
		}
	}
}

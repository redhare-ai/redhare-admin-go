package asynq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hibiken/asynq"
)

const (
	RedisTypeSingle   = "single"
	RedisTypeCluster  = "cluster"
	RedisTypeSentinel = "sentinel"
)

// MessagePayload defines the data structure.
type MessagePayload any

// Creator defines the data structure.
type Creator func() any

// MessageHandler defines the data structure.
type MessageHandler func(string, MessagePayload) error

// ServerOption defines the data structure.
type ServerOption func(*Server)

// Server defines the data structure.
type Server struct {
	mu sync.Mutex

	started          atomic.Bool
	schedulerStarted atomic.Bool

	server    *asynq.Server
	client    *asynq.Client
	scheduler *asynq.Scheduler
	inspector *asynq.Inspector
	mux       *asynq.ServeMux

	redisType string
	redisURI  string
	addresses []string
	username  *string
	password  *string
	db        *int
	poolSize  *int

	dialTimeout  *time.Duration
	readTimeout  *time.Duration
	writeTimeout *time.Duration

	maxRedirects     *int
	masterName       *string
	sentinelUsername *string
	sentinelPassword *string
	network          *string

	asynqConfig   asynq.Config
	schedulerOpts asynq.SchedulerOpts

	codec string

	entryMu   sync.RWMutex
	entryIDs  map[string]string
	typeNames sync.Map

	gracefullyShutdown bool
}

// NewServer creates a new instance.
func NewServer(opts ...ServerOption) *Server {
	s := &Server{
		mux:       asynq.NewServeMux(),
		redisType: RedisTypeSingle,
		addresses: []string{"127.0.0.1:6379"},
		asynqConfig: asynq.Config{
			Concurrency: 20,
		},
		schedulerOpts:      asynq.SchedulerOpts{},
		codec:              "json",
		entryIDs:           make(map[string]string),
		gracefullyShutdown: false,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// TaskTypeExists implements the TaskTypeExists method.
func (s *Server) TaskTypeExists(taskType string) bool {
	_, ok := s.typeNames.Load(taskType)
	return ok
}

// GetRegisteredTaskTypes implements the GetRegisteredTaskTypes method.
func (s *Server) GetRegisteredTaskTypes() []string {
	items := make([]string, 0)
	s.typeNames.Range(func(key, _ any) bool {
		if t, ok := key.(string); ok {
			items = append(items, t)
		}
		return true
	})
	return items
}

// RegisterSubscriber implements the RegisterSubscriber method.
func (s *Server) RegisterSubscriber(taskType string, handler MessageHandler, creator Creator) error {
	if stringsTrim(taskType) == "" {
		return errors.New("task type is empty")
	}
	if handler == nil {
		return errors.New("handler is nil")
	}

	s.mux.HandleFunc(taskType, func(ctx context.Context, task *asynq.Task) error {
		if creator == nil {
			return handler(task.Type(), task.Payload())
		}
		payload := creator()
		if payload == nil {
			return handler(task.Type(), nil)
		}
		if err := json.Unmarshal(task.Payload(), payload); err != nil {
			return err
		}
		return handler(task.Type(), payload)
	})

	s.typeNames.Store(taskType, true)
	return nil
}

// RegisterSubscriber provides functionality for RegisterSubscriber.
func RegisterSubscriber[T any](srv *Server, taskType string, handler func(string, *T) error) error {
	if srv == nil {
		return errors.New("server is nil")
	}
	return srv.RegisterSubscriber(taskType, func(t string, payload MessagePayload) error {
		v, ok := payload.(*T)
		if !ok {
			return errors.New("invalid payload type")
		}
		return handler(t, v)
	}, func() any {
		var v T
		return &v
	})
}

// NewTask creates a new instance.
func (s *Server) NewTask(typeName string, msg any, opts ...asynq.Option) error {
	if stringsTrim(typeName) == "" {
		return errors.New("typeName cannot be empty")
	}
	if err := s.ensureClient(); err != nil {
		return err
	}
	payload, err := marshalPayload(msg)
	if err != nil {
		return err
	}
	t := asynq.NewTask(typeName, payload, opts...)
	_, err = s.client.Enqueue(t, opts...)
	return err
}

// NewWaitResultTask creates a new instance.
func (s *Server) NewWaitResultTask(typeName string, msg any, opts ...asynq.Option) error {
	if stringsTrim(typeName) == "" {
		return errors.New("typeName cannot be empty")
	}
	if err := s.ensureClient(); err != nil {
		return err
	}
	if err := s.ensureInspector(); err != nil {
		return err
	}
	payload, err := marshalPayload(msg)
	if err != nil {
		return err
	}
	t := asynq.NewTask(typeName, payload, opts...)
	info, err := s.client.Enqueue(t, opts...)
	if err != nil {
		return err
	}
	return waitResult(s.inspector, info)
}

func waitResult(inspector *asynq.Inspector, info *asynq.TaskInfo) error {
	for {
		taskInfo, err := inspector.GetTaskInfo(info.Queue, info.ID)
		if err != nil {
			return err
		}
		switch taskInfo.State {
		case asynq.TaskStateCompleted, asynq.TaskStateArchived:
			return nil
		case asynq.TaskStateRetry:
			return fmt.Errorf("task state is %s", taskInfo.State.String())
		default:
			time.Sleep(200 * time.Millisecond)
		}
	}
}

// NewPeriodicTask creates a new instance.
func (s *Server) NewPeriodicTask(cronSpec, typeName string, msg any, opts ...asynq.Option) (string, error) {
	if stringsTrim(cronSpec) == "" {
		return "", errors.New("cronSpec cannot be empty")
	}
	if stringsTrim(typeName) == "" {
		return "", errors.New("typeName cannot be empty")
	}
	if err := s.ensureScheduler(); err != nil {
		return "", err
	}
	if !s.schedulerStarted.Load() {
		if err := s.scheduler.Start(); err != nil {
			return "", err
		}
		s.schedulerStarted.Store(true)
	}

	payload, err := marshalPayload(msg)
	if err != nil {
		return "", err
	}
	t := asynq.NewTask(typeName, payload, opts...)
	entryID, err := s.scheduler.Register(cronSpec, t, opts...)
	if err != nil {
		return "", err
	}

	s.entryMu.Lock()
	s.entryIDs[typeName] = entryID
	s.entryMu.Unlock()
	return entryID, nil
}

// RemovePeriodicTask implements the RemovePeriodicTask method.
func (s *Server) RemovePeriodicTask(taskID string) error {
	s.entryMu.Lock()
	entryID := s.entryIDs[taskID]
	if entryID != "" {
		delete(s.entryIDs, taskID)
	}
	s.entryMu.Unlock()

	if entryID == "" {
		return fmt.Errorf("[%s] periodic task not exist", taskID)
	}
	if s.scheduler == nil {
		return nil
	}
	return s.scheduler.Unregister(entryID)
}

// RemoveAllPeriodicTask implements the RemoveAllPeriodicTask method.
func (s *Server) RemoveAllPeriodicTask() {
	s.entryMu.Lock()
	ids := make([]string, 0, len(s.entryIDs))
	for _, id := range s.entryIDs {
		ids = append(ids, id)
	}
	s.entryIDs = make(map[string]string)
	s.entryMu.Unlock()

	if s.scheduler == nil {
		return
	}
	for _, id := range ids {
		_ = s.scheduler.Unregister(id)
	}
}

// Start implements the Start method.
func (s *Server) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.started.Load() {
		return nil
	}

	if err := s.ensureSchedulerLocked(); err != nil {
		return err
	}
	if !s.schedulerStarted.Load() {
		if err := s.scheduler.Start(); err != nil {
			return err
		}
		s.schedulerStarted.Store(true)
	}

	if err := s.ensureServerLocked(); err != nil {
		return err
	}

	s.started.Store(true)
	go func() {
		_ = s.server.Run(s.mux)
	}()

	_ = ctx
	return nil
}

// Stop implements the Stop method.
func (s *Server) Stop(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.started.Store(false)

	if s.client != nil {
		_ = s.client.Close()
		s.client = nil
	}
	if s.inspector != nil {
		_ = s.inspector.Close()
		s.inspector = nil
	}
	if s.scheduler != nil {
		s.scheduler.Shutdown()
		s.scheduler = nil
		s.schedulerStarted.Store(false)
	}
	if s.server != nil {
		if s.gracefullyShutdown {
			s.server.Shutdown()
		} else {
			s.server.Stop()
		}
		s.server = nil
	}

	_ = ctx
	return nil
}

// Endpoint implements the Endpoint method.
func (s *Server) Endpoint() (*url.URL, error) {
	return nil, nil
}

func marshalPayload(msg any) ([]byte, error) {
	if msg == nil {
		return []byte("{}"), nil
	}
	switch v := msg.(type) {
	case []byte:
		return v, nil
	default:
		return json.Marshal(v)
	}
}

func (s *Server) ensureServerLocked() error {
	if s.server != nil {
		return nil
	}
	connOpt, err := s.newRedisConnOpt()
	if err != nil {
		return err
	}
	s.server = asynq.NewServer(connOpt, s.asynqConfig)
	return nil
}

func (s *Server) ensureClient() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.client != nil {
		return nil
	}
	connOpt, err := s.newRedisConnOpt()
	if err != nil {
		return err
	}
	s.client = asynq.NewClient(connOpt)
	return nil
}

func (s *Server) ensureInspector() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.inspector != nil {
		return nil
	}
	connOpt, err := s.newRedisConnOpt()
	if err != nil {
		return err
	}
	s.inspector = asynq.NewInspector(connOpt)
	return nil
}

func (s *Server) ensureScheduler() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ensureSchedulerLocked()
}

func (s *Server) ensureSchedulerLocked() error {
	if s.scheduler != nil {
		return nil
	}
	connOpt, err := s.newRedisConnOpt()
	if err != nil {
		return err
	}
	s.scheduler = asynq.NewScheduler(connOpt, &s.schedulerOpts)
	return nil
}

func (s *Server) newRedisConnOpt() (asynq.RedisConnOpt, error) {
	if stringsTrim(s.redisURI) != "" {
		return asynq.ParseRedisURI(s.redisURI)
	}

	switch s.redisType {
	case RedisTypeCluster:
		op := &asynq.RedisClusterClientOpt{Addrs: append([]string{}, s.addresses...)}
		if s.username != nil {
			op.Username = *s.username
		}
		if s.password != nil {
			op.Password = *s.password
		}
		if s.dialTimeout != nil {
			op.DialTimeout = *s.dialTimeout
		}
		if s.readTimeout != nil {
			op.ReadTimeout = *s.readTimeout
		}
		if s.writeTimeout != nil {
			op.WriteTimeout = *s.writeTimeout
		}
		if s.maxRedirects != nil {
			op.MaxRedirects = *s.maxRedirects
		}
		return op, nil

	case RedisTypeSentinel:
		op := &asynq.RedisFailoverClientOpt{SentinelAddrs: append([]string{}, s.addresses...), MasterName: "mymaster"}
		if s.masterName != nil {
			op.MasterName = *s.masterName
		}
		if s.username != nil {
			op.Username = *s.username
		}
		if s.password != nil {
			op.Password = *s.password
		}
		if s.sentinelUsername != nil {
			op.SentinelUsername = *s.sentinelUsername
		}
		if s.sentinelPassword != nil {
			op.SentinelPassword = *s.sentinelPassword
		}
		if s.db != nil {
			op.DB = *s.db
		}
		if s.poolSize != nil {
			op.PoolSize = *s.poolSize
		}
		if s.dialTimeout != nil {
			op.DialTimeout = *s.dialTimeout
		}
		if s.readTimeout != nil {
			op.ReadTimeout = *s.readTimeout
		}
		if s.writeTimeout != nil {
			op.WriteTimeout = *s.writeTimeout
		}
		return op, nil

	default:
		addr := "127.0.0.1:6379"
		if len(s.addresses) > 0 {
			addr = s.addresses[0]
		}
		op := &asynq.RedisClientOpt{Addr: addr}
		if s.username != nil {
			op.Username = *s.username
		}
		if s.password != nil {
			op.Password = *s.password
		}
		if s.db != nil {
			op.DB = *s.db
		}
		if s.poolSize != nil {
			op.PoolSize = *s.poolSize
		}
		if s.dialTimeout != nil {
			op.DialTimeout = *s.dialTimeout
		}
		if s.readTimeout != nil {
			op.ReadTimeout = *s.readTimeout
		}
		if s.writeTimeout != nil {
			op.WriteTimeout = *s.writeTimeout
		}
		if s.network != nil {
			op.Network = *s.network
		}
		return op, nil
	}
}

func stringsTrim(s string) string {
	return strings.TrimSpace(s)
}

// WithCodec provides functionality for WithCodec.
func WithCodec(codec string) ServerOption {
	return func(s *Server) {
		if stringsTrim(codec) != "" {
			s.codec = codec
		}
	}
}

// WithRedisType provides functionality for WithRedisType.
func WithRedisType(redisType string) ServerOption {
	return func(s *Server) {
		s.redisType = redisType
	}
}

// WithRedisURI provides functionality for WithRedisURI.
func WithRedisURI(uri string) ServerOption {
	return func(s *Server) {
		s.redisURI = uri
	}
}

// WithRedisAddress provides functionality for WithRedisAddress.
func WithRedisAddress(address string) ServerOption {
	return func(s *Server) {
		s.addresses = []string{address}
	}
}

// WithRedisAddresses provides functionality for WithRedisAddresses.
func WithRedisAddresses(addresses []string) ServerOption {
	return func(s *Server) {
		s.addresses = append([]string{}, addresses...)
	}
}

// WithRedisDB provides functionality for WithRedisDB.
func WithRedisDB(db int) ServerOption {
	return func(s *Server) {
		s.db = &db
	}
}

// WithRedisPoolSize provides functionality for WithRedisPoolSize.
func WithRedisPoolSize(size int) ServerOption {
	return func(s *Server) {
		s.poolSize = &size
	}
}

// WithRedisUsername provides functionality for WithRedisUsername.
func WithRedisUsername(username string) ServerOption {
	return func(s *Server) {
		s.username = &username
	}
}

// WithRedisPassword provides functionality for WithRedisPassword.
func WithRedisPassword(password string) ServerOption {
	return func(s *Server) {
		s.password = &password
	}
}

// WithLocation provides functionality for WithLocation.
func WithLocation(location string) ServerOption {
	return func(s *Server) {
		loc := time.Local
		if parsed, err := time.LoadLocation(location); err == nil {
			loc = parsed
		} else if strings.EqualFold(location, "UTC") {
			loc = time.UTC
		}
		s.schedulerOpts.Location = loc
	}
}

// WithConcurrency provides functionality for WithConcurrency.
func WithConcurrency(concurrency int) ServerOption {
	return func(s *Server) {
		s.asynqConfig.Concurrency = concurrency
	}
}

// WithQueues provides functionality for WithQueues.
func WithQueues(queues map[string]int) ServerOption {
	return func(s *Server) {
		s.asynqConfig.Queues = queues
	}
}

// WithGroupMaxSize provides functionality for WithGroupMaxSize.
func WithGroupMaxSize(sz int) ServerOption {
	return func(s *Server) {
		s.asynqConfig.GroupMaxSize = sz
	}
}

// WithHealthCheckInterval provides functionality for WithHealthCheckInterval.
func WithHealthCheckInterval(d time.Duration) ServerOption {
	return func(s *Server) {
		s.asynqConfig.HealthCheckInterval = d
	}
}

// WithDelayedTaskCheckInterval provides functionality for WithDelayedTaskCheckInterval.
func WithDelayedTaskCheckInterval(d time.Duration) ServerOption {
	return func(s *Server) {
		s.asynqConfig.DelayedTaskCheckInterval = d
	}
}

// WithGroupMaxDelay provides functionality for WithGroupMaxDelay.
func WithGroupMaxDelay(d time.Duration) ServerOption {
	return func(s *Server) {
		s.asynqConfig.GroupMaxDelay = d
	}
}

// WithGroupGracePeriod provides functionality for WithGroupGracePeriod.
func WithGroupGracePeriod(d time.Duration) ServerOption {
	return func(s *Server) {
		s.asynqConfig.GroupGracePeriod = d
	}
}

// WithShutdownTimeout provides functionality for WithShutdownTimeout.
func WithShutdownTimeout(d time.Duration) ServerOption {
	return func(s *Server) {
		s.asynqConfig.ShutdownTimeout = d
	}
}

// WithDialTimeout provides functionality for WithDialTimeout.
func WithDialTimeout(d time.Duration) ServerOption {
	return func(s *Server) {
		s.dialTimeout = &d
	}
}

// WithReadTimeout provides functionality for WithReadTimeout.
func WithReadTimeout(d time.Duration) ServerOption {
	return func(s *Server) {
		s.readTimeout = &d
	}
}

// WithWriteTimeout provides functionality for WithWriteTimeout.
func WithWriteTimeout(d time.Duration) ServerOption {
	return func(s *Server) {
		s.writeTimeout = &d
	}
}

// WithGracefullyShutdown provides functionality for WithGracefullyShutdown.
func WithGracefullyShutdown(enable bool) ServerOption {
	return func(s *Server) {
		s.gracefullyShutdown = enable
	}
}

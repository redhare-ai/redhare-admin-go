package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/goccy/go-yaml"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"redhare-admin/pkg/appkernel"
	"redhare-admin/pkg/applog"
	conf "redhare-admin/pkg/conf/v1"
)

// Context holds runtime config and logger instances.
type Context struct {
	cfg     *conf.Bootstrap
	appInfo *conf.AppInfo
	logger  log.Logger

	rootCtx context.Context
	cancel  context.CancelFunc
}

// NewContext creates a new instance.
func NewContext(parent context.Context, ai *conf.AppInfo) *Context {
	if parent == nil {
		parent = context.Background()
	}
	rootCtx, cancel := context.WithCancel(parent)
	ctx := &Context{
		cfg:     nil,
		appInfo: &conf.AppInfo{},
		logger:  log.DefaultLogger,
		rootCtx: rootCtx,
		cancel:  cancel,
	}
	if ai != nil {
		ctx.appInfo = ai
	}
	fillAppInfo(ctx.appInfo)
	return ctx
}

// NewContextWithParam creates a new instance.
func NewContextWithParam(parent context.Context, ai *conf.AppInfo, cfg *conf.Bootstrap, logger log.Logger) *Context {
	ctx := NewContext(parent, ai)
	ctx.cfg = cfg
	if logger != nil {
		ctx.logger = logger
	}
	return ctx
}

// Context implements the Context method.
func (c *Context) Context() context.Context {
	if c == nil || c.rootCtx == nil {
		return context.Background()
	}
	return c.rootCtx
}

// CancelContext implements the CancelContext method.
func (c *Context) CancelContext() {
	if c == nil || c.cancel == nil {
		return
	}
	c.cancel()
}

// GetConfig implements the GetConfig method.
func (c *Context) GetConfig() *conf.Bootstrap {
	if c == nil {
		return nil
	}
	return c.cfg
}

// GetLogger implements the GetLogger method.
func (c *Context) GetLogger() log.Logger {
	if c == nil || c.logger == nil {
		return log.DefaultLogger
	}
	return c.logger
}

// NewLoggerHelper creates a new instance.
func (c *Context) NewLoggerHelper(moduleName string) *log.Helper {
	return log.NewHelper(log.With(c.GetLogger(), "module", moduleName))
}

// GetAppInfo implements the GetAppInfo method.
func (c *Context) GetAppInfo() *conf.AppInfo {
	if c == nil {
		return nil
	}
	return c.appInfo
}

// NewApp creates a new instance.
func NewApp(_ *Context, srv ...appkernel.Server) *appkernel.App {
	return appkernel.New(srv...)
}

// InitAppFunc defines the data structure.
type InitAppFunc func(ctx *Context) (app *appkernel.App, cleanup func(), err error)

// RunApp provides functionality for RunApp.
func RunApp(ctx *Context, initApp InitAppFunc) error {
	if ctx == nil {
		return errors.New("bootstrap context is nil")
	}

	confPath := defaultConfPath
	for i := 0; i < len(os.Args); i++ {
		if os.Args[i] == "-conf" || os.Args[i] == "--conf" || os.Args[i] == "-c" {
			if i+1 < len(os.Args) {
				confPath = os.Args[i+1]
			}
		}
	}

	cfg, err := loadBootstrapConfig(confPath)
	if err != nil {
		return err
	}
	ctx.cfg = cfg

	app, cleanup, err := initApp(ctx)
	if err != nil {
		return err
	}
	if cleanup != nil {
		defer cleanup()
	}

	ctx.NewLoggerHelper("bootstrap").Infof("starting %s/%s version=%s", ctx.appInfo.GetProject(), ctx.appInfo.GetAppId(), ctx.appInfo.GetVersion())

	return app.Run()
}

const defaultConfPath = "../../configs"

func loadBootstrapConfig(confPath string) (*conf.Bootstrap, error) {
	if strings.TrimSpace(confPath) == "" {
		confPath = defaultConfPath
	}

	path := confPath
	st, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("config path invalid: %w", err)
	}

	if st.IsDir() {
		cfg, err := loadBootstrapConfigFromDir(path)
		if err != nil {
			return nil, err
		}
		return cfg, nil
	}

	buf, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config failed: %w", err)
	}

	cfg := &conf.Bootstrap{}
	if err := unmarshalBootstrapYAML(buf, cfg); err != nil {
		return nil, fmt.Errorf("parse config failed: %w", err)
	}

	return cfg, nil
}

func loadBootstrapConfigFromDir(dir string) (*conf.Bootstrap, error) {
	candidates := []string{
		"bootstrap.yaml",
		"bootstrap.yml",
		"config.yaml",
		"config.yml",
	}
	for _, name := range candidates {
		candidate := filepath.Join(dir, name)
		if _, err := os.Stat(candidate); err == nil {
			return loadBootstrapConfig(candidate)
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read config directory failed: %w", err)
	}

	cfg := &conf.Bootstrap{}
	fileCount := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".yaml") && !strings.HasSuffix(name, ".yml") {
			continue
		}

		path := filepath.Join(dir, name)
		buf, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read config failed: %w", err)
		}
		part := &conf.Bootstrap{}
		if err := unmarshalBootstrapYAML(buf, part); err != nil {
			return nil, fmt.Errorf("parse config failed: %w", err)
		}
		proto.Merge(cfg, part)
		fileCount++
	}

	if fileCount == 0 {
		return nil, fmt.Errorf("no config file found in %s", dir)
	}

	return cfg, nil
}

func unmarshalBootstrapYAML(buf []byte, out *conf.Bootstrap) error {
	jsonData, err := yaml.YAMLToJSON(buf)
	if err != nil {
		return err
	}
	return protojson.UnmarshalOptions{
		DiscardUnknown: true,
	}.Unmarshal(jsonData, out)
}

func fillAppInfo(ai *conf.AppInfo) {
	if ai == nil {
		return
	}
	if ai.StartTime == nil {
		ai.StartTime = timestamppb.Now()
	}
	if ai.InstanceId == "" {
		host, _ := os.Hostname()
		ai.InstanceId = host
	}
	if ai.Hostname == "" {
		host, _ := os.Hostname()
		ai.Hostname = host
	}
}

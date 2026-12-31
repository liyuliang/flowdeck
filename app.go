package main

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"flowdeck/internal/appconfig"
	"flowdeck/internal/auth"
	"flowdeck/internal/commandrunner"
	"flowdeck/internal/store"
	"flowdeck/internal/terminal"
	"flowdeck/internal/updater"
	"flowdeck/internal/version"
	"flowdeck/internal/yunxiao"
)

// AppState 是前端展示所需的应用状态。
type AppState struct {
	LoggedIn    bool   `json:"loggedIn"`
	OrgID       string `json:"orgId"`
	OrgName     string `json:"orgName"`
	Site        string `json:"site"`
	BaseURL     string `json:"baseUrl"`
	RedirectURI string `json:"redirectUri"`
}

// App 是暴露给前端（Wails 绑定）的应用对象。
type App struct {
	ctx     context.Context
	store   *appconfig.Store
	db      *store.Store
	auth    *auth.Manager
	api     *yunxiao.Client
	hc      *http.Client
	loginMu sync.Mutex

	termMu    sync.Mutex
	term      *terminal.Manager
	cmdMu     sync.Mutex
	cmds      *commandrunner.Manager
	updMu     sync.Mutex
	lastUpdate *updater.UpdateInfo

	secMu  sync.Mutex
	locked bool
}

func (a *App) baseCtx() context.Context {
	if a.ctx != nil {
		return a.ctx
	}
	return context.Background()
}

func NewApp() *App {
	return &App{}
}

// startup 在应用启动时被 Wails 调用。
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.hc = &http.Client{Timeout: 30 * time.Second}

	cfgStore, err := appconfig.OpenStore()
	if err != nil {
		// 配置文件损坏时降级为内存配置，保证应用仍能启动。
		cfgStore = appconfig.NewMemoryStore()
	}
	a.store = cfgStore
	cfg := cfgStore.Get()
	a.auth = auth.NewManager(cfgStore, a.hc)
	a.api = yunxiao.NewClient(cfg.BaseURL, a.auth, a.hc)
	if db, err := store.Open(""); err == nil {
		a.db = db
	}
	_ = updater.CleanupOldBinary()
	a.initSecurity()
	a.startupUpdateCheck()
}

// shutdown 在应用退出时回收所有 PTY 与本地命令子进程。
func (a *App) shutdown(ctx context.Context) {
	a.termMu.Lock()
	term := a.term
	a.termMu.Unlock()
	if term != nil {
		term.CloseAll()
	}
	a.cmdMu.Lock()
	cmds := a.cmds
	a.cmdMu.Unlock()
	if cmds != nil {
		cmds.CloseAll()
	}
}

// GetVersion 返回编译期注入的版本号。
func (a *App) GetVersion() string {
	return version.Version
}

func (a *App) GetState() AppState {
	cfg := a.store.Get()
	return AppState{
		LoggedIn:    a.auth.LoggedIn(),
		OrgID:       cfg.OrgID,
		OrgName:     cfg.OrgName,
		Site:        cfg.Site,
		BaseURL:     cfg.BaseURL,
		RedirectURI: cfg.RedirectURI,
	}
}

// Login 打开系统浏览器完成云效 OAuth 授权，成功后回调本地并保存登录态。
func (a *App) Login() error {
	a.loginMu.Lock()
	defer a.loginMu.Unlock()

	ctx, cancel := context.WithTimeout(a.ctx, 5*time.Minute)
	defer cancel()
	return a.auth.Login(ctx, func(authorizeURL string) error {
		runtime.BrowserOpenURL(a.ctx, authorizeURL)
		return nil
	})
}

// Logout 退出登录并清除本机保存的登录凭据。
func (a *App) Logout() error {
	return a.auth.Logout()
}

// SetOrganization 记录当前选择的组织。
func (a *App) SetOrganization(orgID, orgName string) error {
	return a.store.Update(func(c *appconfig.Config) {
		c.OrgID = orgID
		c.OrgName = orgName
	})
}

// ListOrganizations 查询当前用户加入的组织列表。
func (a *App) ListOrganizations() ([]yunxiao.Organization, error) {
	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()
	return a.api.ListOrganizations(ctx)
}

// ListPipelines 分页查询当前组织的流水线列表。
func (a *App) ListPipelines(keyword string, page, perPage int) (*yunxiao.PipelinePage, error) {
	cfg := a.store.Get()
	if cfg.OrgID == "" {
		return nil, errors.New("请先选择组织")
	}
	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()
	return a.api.ListPipelines(ctx, cfg.OrgID, keyword, page, perPage)
}

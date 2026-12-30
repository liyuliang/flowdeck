// Package auth 负责管理云效登录态：登录、刷新令牌持久化、访问令牌自动续期。
package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"flowdeck/internal/appconfig"
	"flowdeck/internal/oauth"
	"flowdeck/internal/secret"
)

// ErrNotLoggedIn 表示本机没有可用的登录凭据。
var ErrNotLoggedIn = errors.New("尚未登录云效账号，请先登录")

// Manager 实现登录流程并作为云效接口调用的令牌来源。
type Manager struct {
	store *appconfig.Store
	hc    *http.Client

	mu          sync.Mutex
	accessToken string
	accessExp   time.Time

	metaMu sync.Mutex
	meta   *oauth.Metadata
	metaAt time.Time
}

func NewManager(store *appconfig.Store, hc *http.Client) *Manager {
	return &Manager{store: store, hc: hc}
}

// expiry 根据 expires_in 计算本地过期时间，预留 60 秒余量避免临界失效。
func expiry(seconds int64) time.Time {
	if seconds <= 0 {
		seconds = 3600
	}
	skew := int64(60)
	if seconds <= 120 {
		skew = seconds / 2
	}
	return time.Now().Add(time.Duration(seconds-skew) * time.Second)
}

func (m *Manager) discover(ctx context.Context, baseURL string) (*oauth.Metadata, error) {
	m.metaMu.Lock()
	if m.meta != nil && time.Since(m.metaAt) < time.Hour {
		meta := m.meta
		m.metaMu.Unlock()
		return meta, nil
	}
	m.metaMu.Unlock()

	meta, err := oauth.Discover(ctx, m.hc, baseURL)
	if err != nil {
		return nil, err
	}
	m.metaMu.Lock()
	m.meta = meta
	m.metaAt = time.Now()
	m.metaMu.Unlock()
	return meta, nil
}

// Login 执行浏览器 OAuth 授权登录：发现端点 → 必要时动态注册客户端 → 打开浏览器 → 回调换取令牌。
func (m *Manager) Login(ctx context.Context, openBrowser func(authorizeURL string) error) error {
	cfg := m.store.Get()
	meta, err := m.discover(ctx, cfg.BaseURL)
	if err != nil {
		return err
	}
	clientID := cfg.ClientID
	if clientID == "" {
		clientID, err = oauth.RegisterClient(ctx, m.hc, meta.RegistrationEndpoint, cfg.RedirectURI, oauth.DefaultScope)
		if err != nil {
			return err
		}
		if err := m.store.Update(func(c *appconfig.Config) { c.ClientID = clientID }); err != nil {
			return fmt.Errorf("保存客户端注册信息失败: %w", err)
		}
	}
	flow := &oauth.LoginFlow{
		Meta:        meta,
		ClientID:    clientID,
		RedirectURI: cfg.RedirectURI,
		HTTPClient:  m.hc,
	}
	tok, err := flow.Run(ctx, openBrowser)
	if err != nil {
		return err
	}
	if tok.RefreshToken != "" {
		if err := secret.SaveRefreshToken(cfg.Site, tok.RefreshToken); err != nil {
			return fmt.Errorf("保存登录凭据失败: %w", err)
		}
	}
	m.mu.Lock()
	m.accessToken = tok.AccessToken
	m.accessExp = expiry(tok.ExpiresIn)
	m.mu.Unlock()
	return nil
}

// Logout 清除内存中的访问令牌和系统凭据存储中的刷新令牌。
func (m *Manager) Logout() error {
	m.mu.Lock()
	m.accessToken = ""
	m.accessExp = time.Time{}
	m.mu.Unlock()
	return secret.DeleteRefreshToken(m.store.Get().Site)
}

// LoggedIn 判断本机是否存在有效登录态（内存访问令牌未过期，或存在刷新令牌）。
func (m *Manager) LoggedIn() bool {
	m.mu.Lock()
	valid := m.accessToken != "" && time.Now().Before(m.accessExp)
	m.mu.Unlock()
	if valid {
		return true
	}
	tok, err := secret.LoadRefreshToken(m.store.Get().Site)
	return err == nil && tok != ""
}

// AccessToken 返回有效的访问令牌，过期时自动用刷新令牌续期。
func (m *Manager) AccessToken(ctx context.Context) (string, error) {
	m.mu.Lock()
	if m.accessToken != "" && time.Now().Before(m.accessExp) {
		tok := m.accessToken
		m.mu.Unlock()
		return tok, nil
	}
	m.mu.Unlock()
	return m.refresh(ctx, false)
}

// ForceRefresh 忽略当前缓存强制续期，用于接口返回 401 时重试。
func (m *Manager) ForceRefresh(ctx context.Context) (string, error) {
	return m.refresh(ctx, true)
}

func (m *Manager) refresh(ctx context.Context, force bool) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !force && m.accessToken != "" && time.Now().Before(m.accessExp) {
		return m.accessToken, nil
	}
	cfg := m.store.Get()
	refreshTok, err := secret.LoadRefreshToken(cfg.Site)
	if err != nil {
		return "", fmt.Errorf("读取本机登录凭据失败: %w", err)
	}
	if refreshTok == "" {
		return "", ErrNotLoggedIn
	}
	if cfg.ClientID == "" {
		return "", errors.New("缺少客户端注册信息，请重新登录")
	}
	meta, err := m.discover(ctx, cfg.BaseURL)
	if err != nil {
		return "", err
	}
	tok, err := oauth.RefreshToken(ctx, m.hc, meta.TokenEndpoint, cfg.ClientID, refreshTok)
	if err != nil {
		var oerr *oauth.Error
		if errors.As(err, &oerr) && oerr.Code == "invalid_grant" {
			// 刷新令牌已失效（到期或被撤销），清理本地凭据并要求重新登录。
			_ = secret.DeleteRefreshToken(cfg.Site)
			return "", ErrNotLoggedIn
		}
		return "", fmt.Errorf("刷新云效登录态失败: %w", err)
	}
	if tok.RefreshToken != "" && tok.RefreshToken != refreshTok {
		if err := secret.SaveRefreshToken(cfg.Site, tok.RefreshToken); err != nil {
			return "", fmt.Errorf("更新本机登录凭据失败: %w", err)
		}
	}
	m.accessToken = tok.AccessToken
	m.accessExp = expiry(tok.ExpiresIn)
	return m.accessToken, nil
}

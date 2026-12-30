package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Token 是令牌端点返回的访问令牌与刷新令牌。
type Token struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	Scope        string `json:"scope"`
}

// LoginFlow 描述一次浏览器授权登录所需的上下文。
type LoginFlow struct {
	Meta        *Metadata
	ClientID    string
	RedirectURI string
	HTTPClient  *http.Client
}

type callbackResult struct {
	code string
	err  error
}

// Run 启动本地 loopback 回调服务、打开浏览器并等待授权码，随后用 PKCE 换取令牌。
// openBrowser 负责用系统默认浏览器打开授权地址；ctx 超时或取消会中止等待。
func (f *LoginFlow) Run(ctx context.Context, openBrowser func(authorizeURL string) error) (*Token, error) {
	if f.Meta == nil || f.ClientID == "" {
		return nil, errors.New("OAuth 配置不完整")
	}
	if f.HTTPClient == nil {
		f.HTTPClient = &http.Client{Timeout: 30 * time.Second}
	}
	redirect, err := url.Parse(f.RedirectURI)
	if err != nil || redirect.Host == "" {
		return nil, fmt.Errorf("无效的回调地址: %s", f.RedirectURI)
	}
	host := redirect.Hostname()
	if redirect.Scheme != "http" || (host != "127.0.0.1" && host != "localhost") {
		return nil, fmt.Errorf("仅支持本机 loopback 回调地址: %s", f.RedirectURI)
	}

	ln, err := net.Listen("tcp", redirect.Host)
	if err != nil {
		return nil, fmt.Errorf("回调端口 %s 不可用（可能被其他程序占用），请释放端口后重试: %w", redirect.Port(), err)
	}

	verifier, err := NewCodeVerifier()
	if err != nil {
		ln.Close()
		return nil, err
	}
	challenge := CodeChallenge(verifier)
	state, err := NewState()
	if err != nil {
		ln.Close()
		return nil, err
	}

	results := make(chan callbackResult, 1)
	path := redirect.Path
	if path == "" {
		path = "/callback"
	}
	mux := http.NewServeMux()
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		fail := func(msg string) {
			writePage(w, "授权未完成", msg, false)
			select {
			case results <- callbackResult{err: errors.New(msg)}:
			default:
			}
		}
		if e := q.Get("error"); e != "" {
			desc := q.Get("error_description")
			if desc == "" {
				desc = e
			}
			fail("云效授权未通过：" + desc)
			return
		}
		if q.Get("state") != state {
			fail("回调校验失败（state 不匹配），请返回客户端重新登录")
			return
		}
		code := q.Get("code")
		if code == "" {
			fail("回调中缺少授权码，请返回客户端重新登录")
			return
		}
		writePage(w, "授权成功", "已完成云效账号授权，现在可以关闭此页面并返回 FlowDeck。", true)
		select {
		case results <- callbackResult{code: code}:
		default:
		}
	})

	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	authURL := buildAuthorizeURL(f.Meta.AuthorizationEndpoint, f.ClientID, f.RedirectURI, DefaultScope, state, challenge)
	if err := openBrowser(authURL); err != nil {
		return nil, fmt.Errorf("无法打开系统浏览器: %w", err)
	}

	select {
	case res := <-results:
		if res.err != nil {
			return nil, res.err
		}
		return ExchangeCode(ctx, f.HTTPClient, f.Meta.TokenEndpoint, f.ClientID, f.RedirectURI, res.code, verifier)
	case <-ctx.Done():
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, errors.New("等待浏览器授权超时，请重新点击登录")
		}
		return nil, ctx.Err()
	}
}

func buildAuthorizeURL(endpoint, clientID, redirectURI, scope, state, challenge string) string {
	u, err := url.Parse(endpoint)
	if err != nil {
		return endpoint
	}
	q := u.Query()
	q.Set("response_type", "code")
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("scope", scope)
	q.Set("state", state)
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	u.RawQuery = q.Encode()
	return u.String()
}

func writePage(w http.ResponseWriter, title, message string, ok bool) {
	accent := "#f87171"
	if ok {
		accent = "#34d399"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintf(w, `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>%s · FlowDeck</title>
<style>
  html,body{height:100%%;margin:0}
  body{display:flex;align-items:center;justify-content:center;background:#0b1220;color:#e6edf7;
       font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","Microsoft YaHei",sans-serif}
  .card{width:min(460px,86vw);padding:36px 32px;background:#111a2e;border:1px solid #1e2a44;border-radius:14px;text-align:center}
  .dot{width:44px;height:44px;margin:0 auto 18px;border-radius:50%%;background:%s22;border:1px solid %s;display:flex;align-items:center;justify-content:center;color:%s;font-size:22px}
  h1{margin:0 0 10px;font-size:20px;color:#f8fafc}
  p{margin:0;font-size:14px;line-height:1.7;color:#93a6c4}
  .brand{margin-top:22px;font-size:12px;letter-spacing:.08em;color:#5b6f92}
</style></head>
<body><div class="card"><div class="dot">%s</div><h1>%s</h1><p>%s</p><div class="brand">云舵 FLOWDECK</div></div></body></html>`,
		html.EscapeString(title), accent, accent, accent,
		map[bool]string{true: "✓", false: "!"}[ok],
		html.EscapeString(title), html.EscapeString(message))
}

// ExchangeCode 用授权码 + code_verifier 换取访问令牌与刷新令牌。
func ExchangeCode(ctx context.Context, hc *http.Client, tokenEndpoint, clientID, redirectURI, code, verifier string) (*Token, error) {
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirectURI},
		"client_id":     {clientID},
		"code_verifier": {verifier},
	}
	return postToken(ctx, hc, tokenEndpoint, form)
}

// RefreshToken 用刷新令牌换取新的访问令牌；若服务端轮换刷新令牌会一并返回。
func RefreshToken(ctx context.Context, hc *http.Client, tokenEndpoint, clientID, refreshToken string) (*Token, error) {
	form := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"client_id":     {clientID},
	}
	return postToken(ctx, hc, tokenEndpoint, form)
}

func postToken(ctx context.Context, hc *http.Client, tokenEndpoint string, form url.Values) (*Token, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求云效令牌端点失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("读取令牌响应失败: %w", err)
	}
	var out struct {
		Token
		Error
	}
	_ = json.Unmarshal(raw, &out)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if out.Error.Code != "" {
			return nil, &out.Error
		}
		return nil, fmt.Errorf("云效令牌端点返回 HTTP %d: %s", resp.StatusCode, snippet(raw))
	}
	if out.AccessToken == "" {
		return nil, fmt.Errorf("云效令牌响应缺少 access_token")
	}
	tok := out.Token
	return &tok, nil
}

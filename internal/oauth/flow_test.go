package oauth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestLoginFlowSuccess(t *testing.T) {
	// 模拟令牌端点：校验 PKCE 与授权码。
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if r.Form.Get("grant_type") != "authorization_code" {
			t.Errorf("grant_type = %q", r.Form.Get("grant_type"))
		}
		if r.Form.Get("code") != "the-code" {
			t.Errorf("code = %q", r.Form.Get("code"))
		}
		if r.Form.Get("client_id") != "client-1" {
			t.Errorf("client_id = %q", r.Form.Get("client_id"))
		}
		if len(r.Form.Get("code_verifier")) != 43 {
			t.Errorf("code_verifier = %q", r.Form.Get("code_verifier"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"oat-1","refresh_token":"ort-1","token_type":"Bearer","expires_in":86400}`))
	}))
	defer tokenSrv.Close()

	// 回调端口固定为 127.0.0.1:17890；若被占用则跳过测试。
	flow := &LoginFlow{
		Meta: &Metadata{
			AuthorizationEndpoint: "https://account-devops.example/authorize",
			TokenEndpoint:         tokenSrv.URL + "/token",
		},
		ClientID:    "client-1",
		RedirectURI: "http://127.0.0.1:17890/callback",
		HTTPClient:  tokenSrv.Client(),
	}

	var capturedAuthURL string
	openBrowser := func(authorizeURL string) error {
		capturedAuthURL = authorizeURL
		go func() {
			u, err := url.Parse(authorizeURL)
			if err != nil {
				return
			}
			q := u.Query()
			cb, _ := url.Parse(flow.RedirectURI)
			cq := cb.Query()
			cq.Set("code", "the-code")
			cq.Set("state", q.Get("state"))
			cb.RawQuery = cq.Encode()
			// 稍等片刻，确保本地回调服务已就绪。
			for i := 0; i < 50; i++ {
				resp, err := http.Get(cb.String())
				if err == nil {
					resp.Body.Close()
					return
				}
				time.Sleep(20 * time.Millisecond)
			}
		}()
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tok, err := flow.Run(ctx, openBrowser)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if tok.AccessToken != "oat-1" || tok.RefreshToken != "ort-1" {
		t.Fatalf("unexpected token: %+v", tok)
	}

	u, _ := url.Parse(capturedAuthURL)
	q := u.Query()
	if q.Get("response_type") != "code" || q.Get("client_id") != "client-1" ||
		q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" ||
		q.Get("state") == "" || q.Get("redirect_uri") != flow.RedirectURI {
		t.Fatalf("unexpected authorize URL: %s", capturedAuthURL)
	}
}

func TestLoginFlowStateMismatch(t *testing.T) {
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("token endpoint must not be called on state mismatch")
	}))
	defer tokenSrv.Close()

	flow := &LoginFlow{
		Meta:        &Metadata{AuthorizationEndpoint: "https://example/authorize", TokenEndpoint: tokenSrv.URL},
		ClientID:    "client-1",
		RedirectURI: "http://127.0.0.1:17891/callback",
		HTTPClient:  tokenSrv.Client(),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := flow.Run(ctx, func(string) error {
		go func() {
			for i := 0; i < 50; i++ {
				resp, err := http.Get("http://127.0.0.1:17891/callback?code=x&state=forged")
				if err == nil {
					resp.Body.Close()
					return
				}
				time.Sleep(20 * time.Millisecond)
			}
		}()
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "state") {
		t.Fatalf("expected state mismatch error, got %v", err)
	}
}

func TestPostTokenOAuthError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant", "error_description": "refresh token expired"})
	}))
	defer srv.Close()
	_, err := RefreshToken(context.Background(), srv.Client(), srv.URL, "c1", "rt")
	var oerr *Error
	if err == nil || !strings.Contains(err.Error(), "invalid_grant") {
		t.Fatalf("expected oauth error, got %v", err)
	}
	if e, ok := err.(*Error); !ok || e.Code != "invalid_grant" {
		t.Fatalf("expected *oauth.Error, got %T %v", err, e)
	}
	_ = oerr
}

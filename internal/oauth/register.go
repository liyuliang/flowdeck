package oauth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// DefaultScope 仅作授权展示与元数据用途；云效令牌权限等同于授权用户本人。
const DefaultScope = "flow:read flow:read_write"

// Error 是 OAuth 端点返回的标准错误（RFC 6749）。
type Error struct {
	Code        string `json:"error"`
	Description string `json:"error_description"`
}

func (e *Error) Error() string {
	if e.Description != "" {
		return fmt.Sprintf("%s: %s", e.Code, e.Description)
	}
	return e.Code
}

type registrationRequest struct {
	ClientName              string   `json:"client_name"`
	RedirectURIs            []string `json:"redirect_uris"`
	GrantTypes              []string `json:"grant_types"`
	ResponseTypes           []string `json:"response_types"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	Scope                   string   `json:"scope"`
}

type registrationResponse struct {
	ClientID string `json:"client_id"`
	Error
}

// RegisterClient 通过动态客户端注册（RFC 7591）获取公共客户端的 client_id。
func RegisterClient(ctx context.Context, hc *http.Client, endpoint, redirectURI, scope string) (string, error) {
	if endpoint == "" {
		return "", fmt.Errorf("授权服务器未提供动态客户端注册端点")
	}
	payload := registrationRequest{
		ClientName:              "FlowDeck",
		RedirectURIs:            []string{redirectURI},
		GrantTypes:              []string{"authorization_code", "refresh_token"},
		ResponseTypes:           []string{"code"},
		TokenEndpointAuthMethod: "none",
		Scope:                   scope,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("注册 OAuth 客户端失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("读取客户端注册响应失败: %w", err)
	}
	var out registrationResponse
	_ = json.Unmarshal(raw, &out)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if out.Code != "" {
			return "", fmt.Errorf("注册 OAuth 客户端失败: %w", &out.Error)
		}
		return "", fmt.Errorf("注册 OAuth 客户端失败 (HTTP %d): %s", resp.StatusCode, snippet(raw))
	}
	if out.ClientID == "" {
		return "", fmt.Errorf("注册 OAuth 客户端失败: 响应缺少 client_id")
	}
	return out.ClientID, nil
}

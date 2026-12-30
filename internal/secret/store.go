// Package secret 负责把刷新令牌保存到系统凭据存储（Windows 凭据管理器 / macOS Keychain / Secret Service）。
package secret

import (
	"github.com/zalando/go-keyring"
)

const serviceName = "FlowDeck"

func refreshKey(site string) string {
	return "refresh-token:" + site
}

// SaveRefreshToken 保存指定站点的刷新令牌。
func SaveRefreshToken(site, token string) error {
	return keyring.Set(serviceName, refreshKey(site), token)
}

// LoadRefreshToken 读取刷新令牌；不存在时返回空字符串。
func LoadRefreshToken(site string) (string, error) {
	tok, err := keyring.Get(serviceName, refreshKey(site))
	if err == keyring.ErrNotFound {
		return "", nil
	}
	return tok, err
}

// DeleteRefreshToken 删除刷新令牌；不存在时视为成功。
func DeleteRefreshToken(site string) error {
	err := keyring.Delete(serviceName, refreshKey(site))
	if err == keyring.ErrNotFound {
		return nil
	}
	return err
}

func apiKeyKey(baseURL string) string {
	return "projectcheck-api-key:" + baseURL
}

// SaveAPIKey 保存提交总结使用的 AI API Key。
func SaveAPIKey(baseURL, key string) error {
	return keyring.Set(serviceName, apiKeyKey(baseURL), key)
}

// LoadAPIKey 读取 AI API Key；不存在时返回空字符串。
func LoadAPIKey(baseURL string) (string, error) {
	key, err := keyring.Get(serviceName, apiKeyKey(baseURL))
	if err == keyring.ErrNotFound {
		return "", nil
	}
	return key, err
}

// DeleteAPIKey 删除 AI API Key；不存在时视为成功。
func DeleteAPIKey(baseURL string) error {
	err := keyring.Delete(serviceName, apiKeyKey(baseURL))
	if err == keyring.ErrNotFound {
		return nil
	}
	return err
}

package oauth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// NewCodeVerifier 生成 PKCE code_verifier（32 字节随机数的 base64url 编码，满足 43~128 位要求）。
func NewCodeVerifier() (string, error) {
	return randomToken(32)
}

// CodeChallenge 计算 S256 挑战值：BASE64URL(SHA256(verifier))。
func CodeChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// NewState 生成用于防 CSRF 的 state 参数。
func NewState() (string, error) {
	return randomToken(16)
}

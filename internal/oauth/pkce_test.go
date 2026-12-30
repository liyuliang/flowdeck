package oauth

import "testing"

// 使用 RFC 7636 附录 B 的测试向量校验 S256 计算。
func TestCodeChallengeRFC7636Vector(t *testing.T) {
	verifier := "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	const want = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
	if got := CodeChallenge(verifier); got != want {
		t.Fatalf("CodeChallenge() = %q, want %q", got, want)
	}
}

func TestRandomTokens(t *testing.T) {
	v1, err := NewCodeVerifier()
	if err != nil {
		t.Fatal(err)
	}
	v2, err := NewCodeVerifier()
	if err != nil {
		t.Fatal(err)
	}
	if len(v1) != 43 || v1 == v2 {
		t.Fatalf("unexpected verifier: len=%d, distinct=%v", len(v1), v1 != v2)
	}
	s1, _ := NewState()
	s2, _ := NewState()
	if s1 == "" || s1 == s2 {
		t.Fatalf("state should be random and non-empty")
	}
}

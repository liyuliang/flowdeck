package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitizeCell(t *testing.T) {
	cases := map[string]string{
		"=SUM(A1:A2)": "'=SUM(A1:A2)",
		"+cmd":        "'+cmd",
		"-2+3":        "'-2+3",
		"@SUM(1)":     "'@SUM(1)",
		"a\nb":        "a b",
		" normal ":    "normal",
	}
	for in, want := range cases {
		if got := SanitizeCell(in); got != want {
			t.Errorf("SanitizeCell(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWriteCSV(t *testing.T) {
	p := filepath.Join(t.TempDir(), "out.csv")
	n, err := WriteCSV(p, []string{"名称", "值"}, [][]string{{"order-prod", "=1+1"}, {"x", "中文"}})
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("rows = %d, want 2", n)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.HasPrefix(s, "\xef\xbb\xbf") {
		t.Error("缺少 UTF-8 BOM")
	}
	if !strings.Contains(s, "'=1+1") || !strings.Contains(s, "中文") {
		t.Errorf("内容异常: %s", s)
	}
}

package terminal

import (
	"testing"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func TestDecodeOutput(t *testing.T) {
	if got := DecodeOutput([]byte("hello 中文")); got != "hello 中文" {
		t.Fatalf("utf8 decode: %q", got)
	}
	gbk, err := simplifiedchinese.GBK.NewEncoder().Bytes([]byte("中文输出"))
	if err != nil {
		t.Fatal(err)
	}
	got := DecodeOutput(gbk)
	if got != "中文输出" || !utf8.ValidString(got) {
		t.Fatalf("gbk decode: %q", got)
	}
}

func TestFrameWriterCoalesces(t *testing.T) {
	var chunks [][]byte
	fw := newFrameWriter(func(p []byte) {
		chunks = append(chunks, append([]byte(nil), p...))
	})
	fw.push([]byte("ab"))
	fw.push([]byte("cd"))
	time.Sleep(80 * time.Millisecond)
	fw.close()
	if len(chunks) != 1 || string(chunks[0]) != "abcd" {
		t.Fatalf("expected coalesced frame, got %q", chunks)
	}
}

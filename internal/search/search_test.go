package search

import (
	"strings"
	"testing"
)

func TestCompileFuzzyAndMatch(t *testing.T) {
	c, err := Compile(Matcher{Pattern: "order prod"})
	if err != nil {
		t.Fatal(err)
	}
	if c.Regex != nil || len(c.Tokens) != 2 {
		t.Fatalf("expected 2 fuzzy tokens, got %+v", c)
	}
	h := c.Match("order-api-prod")
	if h.Score <= 0 || len(h.Ranges) == 0 {
		t.Fatalf("expected hit with ranges, got %+v", h)
	}
	if h := c.Match("gateway-core-prod"); h.Score != 0 {
		t.Fatalf("unexpected hit: %+v", h)
	}
	c, _ = Compile(Matcher{Pattern: "oap"})
	if h := c.Match("order-api-prod"); h.Score == 0 {
		t.Fatal("expected subsequence match for oap")
	}
}

func TestRegexCompileAndMatch(t *testing.T) {
	c, err := Compile(Matcher{Mode: "regex", Pattern: "/^order-.*-prod$/i"})
	if err != nil {
		t.Fatal(err)
	}
	if h := c.Match("order-api-prod"); h.Score == 0 || len(h.Ranges) != 1 || h.Ranges[0] != (Range{0, 14}) {
		t.Fatalf("unexpected regex hit: %+v", h)
	}
	if h := c.Match("gateway-core-prod"); h.Score != 0 {
		t.Fatalf("unexpected regex hit: %+v", h)
	}
	c, err = Compile(Matcher{Mode: "regex", Pattern: "/^order-.*-prod$/"})
	if err != nil {
		t.Fatal(err)
	}
	if h := c.Match("ORDER-API-PROD"); h.Score == 0 {
		t.Fatal("regex should default case-insensitive")
	}
	c, err = Compile(Matcher{Mode: "regex", Pattern: "/^order-.*-prod$/", CaseSensitive: true})
	if err != nil {
		t.Fatal(err)
	}
	if h := c.Match("ORDER-API-PROD"); h.Score != 0 {
		t.Fatal("case sensitive should reject uppercase")
	}
	c, err = Compile(Matcher{Mode: "regex", Pattern: "/order-prod/", FullText: true})
	if err != nil {
		t.Fatal(err)
	}
	if h := c.Match("gateway-prod", "5494054", "order-prod"); h.Score == 0 {
		t.Fatal("fullText should match extra fields")
	}
}

func TestRegexErrors(t *testing.T) {
	if _, err := Compile(Matcher{Mode: "regex", Pattern: "/(order"}); err == nil || !strings.Contains(err.Error(), "正则无效") {
		t.Fatalf("expected invalid regex error, got %v", err)
	}
	if _, err := Compile(Matcher{Mode: "regex", Pattern: strings.Repeat("a", MaxPatternLen+1)}); err == nil || !strings.Contains(err.Error(), "过长") {
		t.Fatalf("expected too long error, got %v", err)
	}
}

func TestFilterStabilityAndRanges(t *testing.T) {
	items := []string{"order-api-prod", "gateway-core-prod", "order-api-staging"}
	out, ranges, err := Filter(items, Matcher{Pattern: "order"}, func(s string) string { return s }, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 || out[0] != "order-api-prod" || out[1] != "order-api-staging" {
		t.Fatalf("unexpected order: %v", out)
	}
	if len(ranges[0]) == 0 || ranges[0][0] != (Range{0, 5}) {
		t.Fatalf("unexpected ranges: %+v", ranges)
	}
}

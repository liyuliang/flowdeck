// Package search 实现流水线本地模糊匹配与 RE2 正则搜索。
package search

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"
)

const MaxPatternLen = 200

type Matcher struct {
	Mode          string `json:"mode"`
	Pattern       string `json:"pattern"`
	FullText      bool   `json:"fullText"`
	CaseSensitive bool   `json:"caseSensitive"`
}

// Range 是以 rune 为单位的 [Start, End) 高亮区间。
type Range struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

type Hit struct {
	Score  int
	Ranges []Range
}

type Compiled struct {
	Empty    bool
	Regex    *regexp.Regexp
	Tokens   []string
	FullText bool
}

type cacheEntry struct {
	key string
	re  *regexp.Regexp
}

var (
	cacheMu  sync.Mutex
	reCache  []cacheEntry
	slashRe  = regexp.MustCompile(`^/([\s\S]*)/([ims]*)$`)
)

// Compile 编译搜索条件；正则使用 Go RE2，避免回溯与语法差异。
func Compile(m Matcher) (*Compiled, error) {
	raw := strings.TrimSpace(m.Pattern)
	if raw == "" {
		return &Compiled{Empty: true}, nil
	}
	slash := slashRe.FindStringSubmatch(raw)
	isRegex := m.Mode == "regex" || slash != nil
	if !isRegex {
		return &Compiled{Tokens: strings.Fields(raw)}, nil
	}
	pat, flags := raw, ""
	if slash != nil {
		pat, flags = slash[1], slash[2]
	}
	if len(pat) > MaxPatternLen {
		return nil, errors.New("正则过长（上限 200 字）")
	}
	if !m.CaseSensitive && !strings.Contains(flags, "i") && !strings.Contains(pat, "(?-i)") {
		flags += "i"
	}
	if flags != "" {
		pat = "(?" + flags + ")" + pat
	}
	cacheMu.Lock()
	for _, e := range reCache {
		if e.key == pat {
			cacheMu.Unlock()
			return &Compiled{Regex: e.re, FullText: m.FullText}, nil
		}
	}
	cacheMu.Unlock()

	re, err := regexp.Compile(pat)
	if err != nil {
		return nil, fmt.Errorf("正则无效：%s", err.Error())
	}
	cacheMu.Lock()
	reCache = append(reCache, cacheEntry{key: pat, re: re})
	if len(reCache) > 10 {
		reCache = reCache[len(reCache)-10:]
	}
	cacheMu.Unlock()
	return &Compiled{Regex: re, FullText: m.FullText}, nil
}

// Match 返回命中分数与名称中的高亮区间（rune 索引）。
func (c *Compiled) Match(name string, extra ...string) Hit {
	if c.Empty {
		return Hit{}
	}
	nameRunes := []rune(name)
	if c.Regex != nil {
		target := name
		if c.FullText {
			target = target + " " + strings.Join(extra, " ")
		}
		loc := c.Regex.FindStringIndex(target)
		if loc == nil {
			return Hit{}
		}
		var ranges []Range
		start := utf8.RuneCountInString(target[:loc[0]])
		end := utf8.RuneCountInString(target[:loc[1]])
		if start < len(nameRunes) && end > start {
			if end > len(nameRunes) {
				end = len(nameRunes)
			}
			ranges = append(ranges, Range{Start: start, End: end})
		}
		return Hit{Score: 3, Ranges: ranges}
	}

	fields := make([]string, 0, 1+len(extra))
	fields = append(fields, name)
	fields = append(fields, extra...)
	score := 0
	var ranges []Range
	for _, tok := range c.Tokens {
		bestScore, bestRanges, ok := 0, []Range{}, false
		tr := []rune(strings.ToLower(tok))
		if len(tr) == 0 {
			continue
		}
		for fi, f := range fields {
			lower := strings.ToLower(f)
			sc, rs := 0, []Range{}
			if idx := strings.Index(lower, strings.ToLower(tok)); idx >= 0 {
				start := utf8.RuneCountInString(lower[:idx])
				end := start + len(tr)
				sc = 2
				if fi == 0 {
					sc++
					rs = append(rs, Range{Start: start, End: end})
				}
			} else {
				fr := []rune(lower)
				j, hits := 0, []int{}
				for k := 0; k < len(fr) && j < len(tr); k++ {
					if fr[k] == tr[j] {
						hits = append(hits, k)
						j++
					}
				}
				if j == len(tr) {
					sc = 1
					if fi == 0 {
						sc++
						for _, h := range hits {
							rs = append(rs, Range{Start: h, End: h + 1})
						}
					}
				}
			}
			if sc > bestScore || (sc > 0 && sc == bestScore && fi == 0 && !ok) {
				bestScore, bestRanges, ok = sc, rs, true
			}
		}
		if !ok {
			return Hit{}
		}
		score += bestScore
		ranges = append(ranges, bestRanges...)
	}
	return Hit{Score: score, Ranges: ranges}
}

// Filter 过滤并按相关度稳定排序，返回各项对应的高亮区间（以原始下标为键）。
func Filter[T any](items []T, m Matcher, nameOf func(T) string, extraOf func(T) []string) ([]T, map[int][]Range, error) {
	compiled, err := Compile(m)
	if err != nil {
		return nil, nil, err
	}
	if compiled.Empty {
		return items, map[int][]Range{}, nil
	}
	type scored struct {
		item  T
		idx   int
		score int
	}
	hits := make(map[int][]Range)
	matched := make([]scored, 0, len(items))
	for i, it := range items {
		var extra []string
		if extraOf != nil {
			extra = extraOf(it)
		}
		h := compiled.Match(nameOf(it), extra...)
		if h.Score == 0 && !compiled.Empty {
			continue
		}
		matched = append(matched, scored{item: it, idx: i, score: h.Score})
		if len(h.Ranges) > 0 {
			hits[i] = h.Ranges
		}
	}
	sort.SliceStable(matched, func(i, j int) bool {
		return matched[i].score > matched[j].score
	})
	out := make([]T, len(matched))
	rangesByPos := make(map[int][]Range, len(hits))
	for pos, s := range matched {
		out[pos] = s.item
		if rs, ok := hits[s.idx]; ok {
			rangesByPos[pos] = rs
		}
	}
	return out, rangesByPos, nil
}

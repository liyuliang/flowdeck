// Package tagging 根据流水线名称与运行时变量推导自动标签（本地，不写回云端）。
package tagging

import (
	"regexp"
	"sort"
	"strings"
)

var prodWordRe = regexp.MustCompile(`(?i)(^|[^a-z0-9])(prod|production|prd|online)([^a-z0-9]|$)`)

var prodCJK = []string{"生产", "线上"}

// IsProdValue 判断一段文本是否表达"生产"语义（按词边界匹配 prod/production/prd/online 或中文 生产/线上）。
func IsProdValue(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	if prodWordRe.MatchString(s) {
		return true
	}
	for _, k := range prodCJK {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}

// Match 是一条自动标签及其证据。
type Match struct {
	Tag    string `json:"tag"`
	Reason string `json:"reason"`
}

// NameTags 根据流水线名称推导自动标签（当前仅 prod 规则）。
func NameTags(name string) []Match {
	if IsProdValue(name) {
		return []Match{{Tag: "prod", Reason: "名称"}}
	}
	return nil
}

func normalizeKey(k string) string {
	r := strings.NewReplacer("_", "", "-", "", " ", "", ".", "")
	return r.Replace(strings.ToLower(strings.TrimSpace(k)))
}

func truthy(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "0", "false", "no", "off", "n", "f":
		return false
	default:
		return true
	}
}

// RuntimeVarTags 根据运行时变量（最近一次运行的 globalParams）推导自动标签：
// 键为 env / envname / env_name / environment / env* 时取变量值；键为 prod 时取真值；值命中生产命名则加 prod 标签。
func RuntimeVarTags(params map[string]string) []Match {
	out := []Match{}
	for k, v := range params {
		nk := normalizeKey(k)
		var evidence string
		if strings.HasPrefix(nk, "env") {
			evidence = v
		} else if nk == "prod" {
			if truthy(v) {
				evidence = "prod"
			}
		} else {
			continue
		}
		if evidence != "" && IsProdValue(evidence) {
			val := strings.TrimSpace(v)
			if len([]rune(val)) > 40 {
				val = string([]rune(val)[:40]) + "…"
			}
			if nk == "prod" {
				out = append(out, Match{Tag: "prod", Reason: "参数 " + k})
			} else {
				out = append(out, Match{Tag: "prod", Reason: "参数 " + k + "=" + val})
			}
		}
	}
	// 去重（同一标签保留第一个证据）并按 reason 排序保证稳定
	seen := map[string]bool{}
	dedup := out[:0]
	for _, m := range out {
		if seen[m.Tag] {
			continue
		}
		seen[m.Tag] = true
		dedup = append(dedup, m)
	}
	sort.Slice(dedup, func(i, j int) bool { return dedup[i].Reason < dedup[j].Reason })
	return dedup
}

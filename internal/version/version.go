// Package version 管理编译期注入的版本号与 SemVer 比较。
package version

import (
	"regexp"
	"strconv"
	"strings"
)

// Version 由构建流程通过 -ldflags "-X flowdeck/internal/version.Version=vX.Y.Z" 注入。
var Version = "dev"

var semverRe = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z.-]+))?(?:\+([0-9A-Za-z.-]+))?$`)

type Semver struct {
	Major      int
	Minor      int
	Patch      int
	Prerelease string
	Build      string
}

// IsDev 判断是否为开发构建（不触发自动更新提示）。
func IsDev(v string) bool {
	s := strings.ToLower(strings.TrimSpace(v))
	return s == "" || s == "dev" || strings.HasPrefix(s, "build-")
}

// ParseSemver 解析 vX.Y.Z[-prerelease][+build]。
func ParseSemver(s string) (Semver, bool) {
	m := semverRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return Semver{}, false
	}
	major, err1 := strconv.Atoi(m[1])
	minor, err2 := strconv.Atoi(m[2])
	patch, err3 := strconv.Atoi(m[3])
	if err1 != nil || err2 != nil || err3 != nil {
		return Semver{}, false
	}
	return Semver{Major: major, Minor: minor, Patch: patch, Prerelease: m[4], Build: m[5]}, true
}

// CompareSemver 返回 -1/0/1；正式版 > 同版本预发布版；无法解析时回退字符串比较。
func CompareSemver(a, b string) int {
	sa, oka := ParseSemver(a)
	sb, okb := ParseSemver(b)
	if oka && okb {
		for _, pair := range [][2]int{{sa.Major, sb.Major}, {sa.Minor, sb.Minor}, {sa.Patch, sb.Patch}} {
			if pair[0] < pair[1] {
				return -1
			}
			if pair[0] > pair[1] {
				return 1
			}
		}
		if sa.Prerelease == "" && sb.Prerelease == "" {
			return 0
		}
		if sa.Prerelease == "" {
			return 1
		}
		if sb.Prerelease == "" {
			return -1
		}
		return comparePrerelease(sa.Prerelease, sb.Prerelease)
	}
	na := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(a), "v"))
	nb := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(b), "v"))
	return strings.Compare(na, nb)
}

func comparePrerelease(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		ia, erra := strconv.Atoi(pa[i])
		ib, errb := strconv.Atoi(pb[i])
		switch {
		case erra == nil && errb == nil:
			if ia < ib {
				return -1
			}
			if ia > ib {
				return 1
			}
		case erra == nil:
			return -1
		case errb == nil:
			return 1
		default:
			if pa[i] < pb[i] {
				return -1
			}
			if pa[i] > pb[i] {
				return 1
			}
		}
	}
	if len(pa) < len(pb) {
		return -1
	}
	if len(pa) > len(pb) {
		return 1
	}
	return 0
}

// IsNewer 判断 latest 是否比 current 新（IsDev 由调用方决定是否抑制提示）。
func IsNewer(current, latest string) bool {
	return CompareSemver(latest, current) > 0
}

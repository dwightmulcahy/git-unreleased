package domain

import (
	"math/big"
	"regexp"
	"strings"
)

var stable = regexp.MustCompile(`^v?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

type Version struct {
	parts [3]*big.Int
}

func ParseVersion(tag string) (Version, bool) {
	m := stable.FindStringSubmatch(tag)
	if m == nil {
		return Version{}, false
	}
	var v Version
	for i := range v.parts {
		v.parts[i], _ = new(big.Int).SetString(m[i+1], 10)
	}
	return v, true
}

func (v Version) Compare(other Version) int {
	for i, n := range v.parts {
		if c := n.Cmp(other.parts[i]); c != 0 {
			return c
		}
	}
	return 0
}

type rule struct {
	pattern *regexp.Regexp
	category string
}

var rules = []rule{
	{regexp.MustCompile(`^\w+(?:\([^)]*\))?!:`), "breaking"},
	{regexp.MustCompile(`(?i)^(feat|feature)(?:\([^)]*\))?:`), "feature"},
	{regexp.MustCompile(`(?i)^(build|chore|fix)?\(deps[^)]*\):|^(deps|bump):|^bump `), "dependency"},
	{regexp.MustCompile(`(?i)^(fix|perf|revert)(?:\([^)]*\))?:`), "fix"},
	{regexp.MustCompile(`(?i)^docs(?:\([^)]*\))?:`), "docs"},
	{regexp.MustCompile(`(?i)^ci(?:\([^)]*\))?:`), "ci"},
	{regexp.MustCompile(`(?i)^test(?:\([^)]*\))?:`), "test"},
	{regexp.MustCompile(`(?i)^refactor(?:\([^)]*\))?:`), "refactor"},
	{regexp.MustCompile(`(?i)^chore(?:\([^)]*\))?:`), "chore"},
	{regexp.MustCompile(`(?i)^style(?:\([^)]*\))?:`), "style"},
	{regexp.MustCompile(`(?i)^build(?:\([^)]*\))?:`), "build"},
}

var breakingFooter = regexp.MustCompile(`(?m)^BREAKING[ -]CHANGE:`)

func Classify(message string) string {
	if breakingFooter.MatchString(message) {
		return "breaking"
	}
	subject, _, _ := strings.Cut(message, "\n")
	for _, r := range rules {
		if r.pattern.MatchString(subject) {
			return r.category
		}
	}
	return "other"
}

func SuggestVersion(tag string, categories []string) string {
	v, ok := ParseVersion(tag)
	if !ok || len(categories) == 0 {
		return "-"
	}
	level := 3
	for _, kind := range categories {
		switch kind {
		case "breaking":
			level = 0
		case "feature":
			if level > 1 {
				level = 1
			}
		case "fix", "dependency", "refactor", "build", "other":
			if level > 2 {
				level = 2
			}
		}
	}
	if level == 3 {
		return "review"
	}
	v.parts[level].Add(v.parts[level], big.NewInt(1))
	for i := level + 1; i < len(v.parts); i++ {
		v.parts[i].SetInt64(0)
	}
	prefix := ""
	if strings.HasPrefix(tag, "v") {
		prefix = "v"
	}
	return prefix + v.parts[0].String() + "." + v.parts[1].String() + "." + v.parts[2].String()
}

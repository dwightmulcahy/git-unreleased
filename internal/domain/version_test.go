package domain

import "testing"

func TestVersion(t *testing.T) {
	for _, s := range []string{"v1.2.3", "0.0.0", "999999999999999999999.0.0"} {
		if _, ok := ParseVersion(s); !ok {
			t.Errorf("rejected %q", s)
		}
	}
	for _, s := range []string{"", "v01.2.3", "1.2", "1.2.3-rc1", "1.2.3+meta"} {
		if _, ok := ParseVersion(s); ok {
			t.Errorf("accepted %q", s)
		}
	}
	a, _ := ParseVersion("v1.2.3")
	b, _ := ParseVersion("1.2.4")
	if a.Compare(b) >= 0 || b.Compare(a) <= 0 || a.Compare(a) != 0 {
		t.Fatal("incorrect version comparison")
	}
}

func TestClassify(t *testing.T) {
	cases := map[string]string{
		"feat!: change": "breaking",
		"fix: x\n\nBREAKING CHANGE: y": "breaking",
		"FEAT(ui): x": "feature",
		"fix(deps): x": "dependency",
		"bump foo": "dependency",
		"perf: x": "fix",
		"docs: x": "docs",
		"ci: x": "ci",
		"test: x": "test",
		"refactor: x": "refactor",
		"chore: x": "chore",
		"style: x": "style",
		"build: x": "build",
		"ordinary": "other",
		"": "other",
	}
	for input, want := range cases {
		if got := Classify(input); got != want {
			t.Errorf("%q: got %q want %q", input, got, want)
		}
	}
}

func TestSuggest(t *testing.T) {
	cases := []struct {
		tag string
		kinds []string
		want string
	}{
		{"bad", []string{"fix"}, "-"},
		{"v1.2.3", nil, "-"},
		{"v1.2.3", []string{"docs"}, "review"},
		{"1.2.3", []string{"fix"}, "1.2.4"},
		{"v1.2.3", []string{"feature", "fix"}, "v1.3.0"},
		{"v1.2.3", []string{"breaking", "feature", "fix"}, "v2.0.0"},
		{"v1.2.3", []string{"fix", "feature", "breaking"}, "v2.0.0"},
		{"999999999999999999999.0.0", []string{"breaking"}, "1000000000000000000000.0.0"},
	}
	for _, c := range cases {
		if got := SuggestVersion(c.tag, c.kinds); got != c.want {
			t.Errorf("%s %v: got %s want %s", c.tag, c.kinds, got, c.want)
		}
	}
}

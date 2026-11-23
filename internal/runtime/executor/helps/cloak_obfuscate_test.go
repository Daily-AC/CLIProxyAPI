package helps

import "testing"

func TestAntigravitySensitiveWordsReplacePrecedenceAndEmptyDeletion(t *testing.T) {
	matcher := BuildAntigravitySensitiveWordMatcher(
		[]string{"North", "Project", "Preview"},
		map[string]string{
			"Project North": "Preview",
			"Project":       "Assistant",
			"Preview":       "Release",
			"RemoveMe ":     "",
			"v1.0":          "$1",
		},
	)
	if matcher == nil {
		t.Fatal("expected non-nil matcher")
	}

	input := "project north, standalone North, Project, Preview, RemoveMe, and v1.0 / v1x0."
	want := "Preview, standalone N\u034Forth, Assistant, Release, , and $1 / v1x0."
	if got := matcher.ObfuscateText(input); got != want {
		t.Fatalf("ObfuscateText() = %q, want %q", got, want)
	}
}

func TestSensitiveWordConfigCacheKeyCollisionFree(t *testing.T) {
	words := []string{"a", "b"}
	k1 := SensitiveWordConfigCacheKey(words, map[string]string{"x": "1=2"})
	k2 := SensitiveWordConfigCacheKey([]string{"a;1:b"}, map[string]string{"x": "1=2"})
	k3 := SensitiveWordConfigCacheKey(words, map[string]string{"x=2:1": "2"})
	if k1 == k2 || k1 == k3 {
		t.Fatalf("expected distinct cache keys, got %q, %q, %q", k1, k2, k3)
	}
}

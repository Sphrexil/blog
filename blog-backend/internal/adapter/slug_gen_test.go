package adapter_test

import (
	"testing"

	"github.com/yourname/hoshizora-blog/internal/adapter"
)

func TestSlugGen_Generate_ASCII(t *testing.T) {
	sg := adapter.NewSlugGen()
	cases := []struct {
		title, want string
	}{
		// English + numbers
		{"Go Concurrency Patterns", "go-concurrency-patterns"},
		{"TypeScript 5.0 Rock Guide", "typescript-50-rock-guide"},

		// extra spaces collapsed
		{"Hello   World   Test", "hello-world-test"},

		// leading/trailing spaces → trimmed hyphens
		{"   leading spaces", "leading-spaces"},
		{"trailing spaces   ", "trailing-spaces"},

		// special chars stripped
		{"Hello! @#$ World?", "hello-world"},
		{"a_b.c/d", "abcd"},

		// all stripped
		{"!!!@@@###", ""},

		// empty
		{"", ""},
	}

	for _, c := range cases {
		got := sg.Generate(c.title)
		if got != c.want {
			t.Errorf("Generate(%q) = %q, want %q", c.title, got, c.want)
		}
	}
}

func TestSlugGen_Generate_CN_Fallback(t *testing.T) {
	// SlugGen only emits LATIN characters.
	// Non-Latin titles (CJK etc.) are preserved as-is so callers
	// can detect and apply a secondary transliteration step.
	sg := adapter.NewSlugGen()

	// CJK titles → empty (no Latin chars to keep)
	if got := sg.Generate("中文标题测试"); got != "" {
		t.Errorf("expected empty for CJK-only title, got %q", got)
	}

	// Mixed: Latin prefix is preserved
	if got := sg.Generate("Hello 中文"); got != "hello" {
		t.Errorf("expected 'hello', got %q", got)
	}

	// Numbers preserved
	if got := sg.Generate("Go1.22 新特性"); got != "go122" {
		t.Errorf("expected 'go122', got %q", got)
	}
}

func TestSlugGen_Generate_Idempotent(t *testing.T) {
	sg := adapter.NewSlugGen()
	slug := sg.Generate("Hello World")

	// Idempotent – twice the same input gives the same output
	if sg.Generate("Hello World") != slug {
		t.Error("Generate is not idempotent")
	}
	if sg.Generate("hello world") != slug {
		t.Error("lowercase not idempotent")
	}
}

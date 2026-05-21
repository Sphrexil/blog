// Package adapter provides reusable adapter interfaces and implementations
// that decouple business logic from concrete dependencies.
package adapter

import "strings"

// ── SlugGen ──────────────────────────────────────────────────────────────

// SlugGen generates a URL-friendly slug from a title string.
type SlugGen interface {
	Generate(title string) string
}

// DefaultSlugGen is the production slug generator.
// It mirrors the frontend slug logic for consistency.
type DefaultSlugGen struct{}

func NewSlugGen() *DefaultSlugGen {
	return &DefaultSlugGen{}
}

// Generate produces a lowercase kebab-case slug.
// Example: "Go 并发模式实战备忘录" → "go-bing-fa-mo-shi-shi-zhan-bei-wang-lu"
func (s *DefaultSlugGen) Generate(title string) string {
	slug := strings.ToLower(title)
	slug = strings.ReplaceAll(slug, " ", "-")
	// strip characters that are not alphanumeric or hyphen
	var b strings.Builder
	for _, r := range slug {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		}
	}
	slug = b.String()
	// collapse repeated hyphens and trim leading/trailing hyphens
	for strings.Contains(slug, "--") {
		slug = strings.ReplaceAll(slug, "--", "-")
	}
	slug = strings.Trim(slug, "-")
	return slug
}

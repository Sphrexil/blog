package tests

import (
	"fmt"
	"testing"
)

func TestMiddlewareJWTMissing(t *testing.T) {
	env := SetupTestEnv(t)
	w := env.do("POST", fmt.Sprintf("/api/v1/articles/%d/like", env.testArticleID), "", nil)
	assertCode(t, "jwt missing", w, 401)
	fmt.Printf("[PASS] TestMiddlewareJWTMissing\n")
}

func TestMiddlewareJWTInvalid(t *testing.T) {
	env := SetupTestEnv(t)
	w := env.do("POST", fmt.Sprintf("/api/v1/articles/%d/like", env.testArticleID), "invalid-token", nil)
	assertCode(t, "jwt invalid", w, 401)
	fmt.Printf("[PASS] TestMiddlewareJWTInvalid\n")
}

func TestMiddlewareAdminOnly(t *testing.T) {
	env := SetupTestEnv(t)

	userToken := env.genUserToken()
	body := []byte(`{"title":"hacker","content":"hack","slug":"hack"}`)
	w := env.do("POST", "/api/v1/articles", userToken, body)
	assertCode(t, "admin-only reject user", w, 403)

	adminToken := env.genAdminToken()
	w = env.do("POST", "/api/v1/articles", adminToken, body)
	assertCode(t, "admin-only allow admin", w, 201)
	fmt.Printf("[PASS] TestMiddlewareAdminOnly\n")
}

func TestStaticRoute(t *testing.T) {
	env := SetupTestEnv(t)
	w := env.Get("/assets/test.txt", "")
	assertCode(t, "static not found", w, 404)
	fmt.Printf("[PASS] TestStaticRoute\n")
}

package tests

import (
	"fmt"
	"testing"
)

func TestLikeToggle(t *testing.T) {
	env := SetupTestEnv(t)

	userToken := env.genUserToken()

	w := env.do("POST", fmt.Sprintf("/api/v1/articles/%d/like", env.testArticleID), userToken, nil)
	assertCode(t, "like first", w, 200)

	w = env.do("POST", fmt.Sprintf("/api/v1/articles/%d/like", env.testArticleID), userToken, nil)
	assertCode(t, "unlike", w, 200)
	fmt.Printf("[PASS] TestLikeToggle\n")
}

func TestBookmarkToggle(t *testing.T) {
	env := SetupTestEnv(t)

	userToken := env.genUserToken()

	w := env.do("POST", fmt.Sprintf("/api/v1/articles/%d/bookmark", env.testArticleID), userToken, nil)
	assertCode(t, "bookmark first", w, 200)

	w = env.do("POST", fmt.Sprintf("/api/v1/articles/%d/bookmark", env.testArticleID), userToken, nil)
	assertCode(t, "unbookmark", w, 200)
	fmt.Printf("[PASS] TestBookmarkToggle\n")
}

func TestLikeNoAuth(t *testing.T) {
	env := SetupTestEnv(t)

	w := env.do("POST", fmt.Sprintf("/api/v1/articles/%d/like", env.testArticleID), "", nil)
	assertCode(t, "like no auth", w, 401)

	w = env.do("POST", fmt.Sprintf("/api/v1/articles/%d/bookmark", env.testArticleID), "", nil)
	assertCode(t, "bookmark no auth", w, 401)
	fmt.Printf("[PASS] TestLikeNoAuth\n")
}

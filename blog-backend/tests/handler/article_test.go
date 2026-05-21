package tests

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestArticleList(t *testing.T) {
	env := SetupTestEnv(t)

	w := env.Get("/api/v1/articles", "")
	assertCode(t, "article list", w, 200)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]interface{})
	if data["total"].(float64) != 0 {
		t.Fatalf("article list: expected total=0, got %v", data["total"])
	}
	fmt.Printf("[PASS] TestArticleList\n")
}

func TestArticleGet(t *testing.T) {
	env := SetupTestEnv(t)

	w := env.Get(fmt.Sprintf("/api/v1/articles/%d", env.testArticleID), "")
	assertCode(t, "article get ok", w, 200)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]interface{})
	if data["title"] != "测试文章" {
		t.Fatalf("article get: expected title=测试文章, got %v", data["title"])
	}

	w = env.Get("/api/v1/articles/99999", "")
	assertCode(t, "article get not found", w, 404)
	fmt.Printf("[PASS] TestArticleGet\n")
}

func TestArticleListWithParams(t *testing.T) {
	env := SetupTestEnv(t)

	w := env.Get("/api/v1/articles?category=life", "")
	assertCode(t, "article list by category", w, 200)

	w = env.Get("/api/v1/articles?q=测试", "")
	assertCode(t, "article list by query", w, 200)

	w = env.Get("/api/v1/articles?page=1&limit=10", "")
	assertCode(t, "article list paginated", w, 200)
	fmt.Printf("[PASS] TestArticleListWithParams\n")
}

func TestArticleCreate(t *testing.T) {
	env := SetupTestEnv(t)

	body := []byte(`{"title":"新文章","content":"内容","slug":"new-article"}`)
	w := env.do("POST", "/api/v1/articles", "", body)
	assertCode(t, "create no auth", w, 401)

	userToken := env.genUserToken()
	w = env.do("POST", "/api/v1/articles", userToken, body)
	assertCode(t, "create non-admin", w, 403)

	adminToken := env.genAdminToken()
	w = env.do("POST", "/api/v1/articles", adminToken, body)
	assertCode(t, "create by admin", w, 201)

	w = env.do("POST", "/api/v1/articles", adminToken, body)
	assertCode(t, "create duplicate slug", w, 500)

	badBody := []byte(`{"content":"no title","slug":"bad"}`)
	w = env.do("POST", "/api/v1/articles", adminToken, badBody)
	assertCode(t, "create no title", w, 500)
	fmt.Printf("[PASS] TestArticleCreate\n")
}

func TestArticleUpdate(t *testing.T) {
	env := SetupTestEnv(t)

	body := []byte(`{"title":"更新后的标题","content":"更新内容","slug":"updated-slug"}`)

	w := env.do("PUT", fmt.Sprintf("/api/v1/articles/%d", env.testArticleID), "", body)
	assertCode(t, "update no auth", w, 401)

	adminToken := env.genAdminToken()
	w = env.do("PUT", fmt.Sprintf("/api/v1/articles/%d", env.testArticleID), adminToken, body)
	assertCode(t, "update by admin", w, 200)

	w = env.Get(fmt.Sprintf("/api/v1/articles/%d", env.testArticleID), "")
	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]interface{})
	if data["title"] != "更新后的标题" {
		t.Fatalf("article update: expected title=更新后的标题, got %v", data["title"])
	}
	fmt.Printf("[PASS] TestArticleUpdate\n")
}

func TestArticleDelete(t *testing.T) {
	env := SetupTestEnv(t)

	adminToken := env.genAdminToken()
	w := env.do("DELETE", fmt.Sprintf("/api/v1/articles/%d", env.testArticleID), adminToken, nil)
	assertCode(t, "delete by admin", w, 200)

	w = env.Get(fmt.Sprintf("/api/v1/articles/%d", env.testArticleID), "")
	assertCode(t, "deleted not found", w, 404)
	fmt.Printf("[PASS] TestArticleDelete\n")
}

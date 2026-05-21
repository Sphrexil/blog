package tests

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestCommentList(t *testing.T) {
	env := SetupTestEnv(t)

	w := env.Get(fmt.Sprintf("/api/v1/articles/%d/comments", env.testArticleID), "")
	assertCode(t, "comment list", w, 200)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]interface{})
	if data["total"].(float64) != 1 {
		t.Fatalf("comment list: expected total=1, got %v", data["total"])
	}

	w = env.Get("/api/v1/articles/99999/comments", "")
	assertCode(t, "comment list no article", w, 200)
	fmt.Printf("[PASS] TestCommentList\n")
}

func TestCommentCreate(t *testing.T) {
	env := SetupTestEnv(t)

	body := []byte(`{"nickname":"访客","content":"测试评论内容"}`)
	w := env.do("POST", fmt.Sprintf("/api/v1/articles/%d/comments", env.testArticleID), "", body)
	assertCode(t, "comment create ok", w, 201)

	body2 := []byte(`{"content":"no nickname"}`)
	w = env.do("POST", fmt.Sprintf("/api/v1/articles/%d/comments", env.testArticleID), "", body2)
	assertCode(t, "comment no nickname", w, 400)

	body3 := []byte(`{"nickname":"visitor"}`)
	w = env.do("POST", fmt.Sprintf("/api/v1/articles/%d/comments", env.testArticleID), "", body3)
	assertCode(t, "comment no content", w, 400)

	body4 := []byte(`{"nickname":"v","content":"test"}`)
	w = env.do("POST", "/api/v1/articles/99999/comments", "", body4)
	assertCode(t, "comment create bad article", w, 500)
	fmt.Printf("[PASS] TestCommentCreate\n")
}

func TestCommentLike(t *testing.T) {
	env := SetupTestEnv(t)

	body := []byte(`{"nickname":"liker","content":"like me"}`)
	w := env.do("POST", fmt.Sprintf("/api/v1/articles/%d/comments", env.testArticleID), "", body)
	assertCode(t, "create comment for like", w, 201)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	commentData := resp["data"].(map[string]interface{})
	commentID := uint(commentData["id"].(float64))

	w = env.do("POST", fmt.Sprintf("/api/v1/comments/%d/like", commentID), "", nil)
	assertCode(t, "comment like ok", w, 200)
	fmt.Printf("[PASS] TestCommentLike\n")
}

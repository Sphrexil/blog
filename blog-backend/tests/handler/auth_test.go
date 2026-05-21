package tests

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestRandomName(t *testing.T) {
	env := SetupTestEnv(t)

	w := env.Get("/api/v1/random-name", "")
	assertCode(t, "random name", w, 200)
	if w.Body.Len() == 0 {
		t.Fatal("random name: body should not be empty")
	}
	fmt.Printf("[PASS] TestRandomName\n")
}

func TestStats(t *testing.T) {
	env := SetupTestEnv(t)

	w := env.Get("/api/v1/stats", "")
	assertCode(t, "stats ok", w, 200)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]interface{})
	if data["articles"].(float64) != 0 {
		t.Fatalf("stats articles: expected 0, got %v", data["articles"])
	}
	fmt.Printf("[PASS] TestStats\n")
}

func TestAuthRegister(t *testing.T) {
	env := SetupTestEnv(t)

	body := []byte(`{"username":"newuser","email":"new@example.com","password":"password123"}`)
	w := env.do("POST", "/api/v1/auth/register", "", body)
	assertCode(t, "register ok", w, 201)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]interface{})
	if data["token"] == "" {
		t.Fatal("register: token should not be empty")
	}

	w = env.do("POST", "/api/v1/auth/register", "", body)
	assertCode(t, "register duplicate", w, 500)

	body2 := []byte(`{"username":"u2","email":"u2@example.com"}`)
	w = env.do("POST", "/api/v1/auth/register", "", body2)
	assertCode(t, "register no password", w, 400)

	body3 := []byte(`{"username":"u3","email":"not-an-email","password":"pass"}`)
	w = env.do("POST", "/api/v1/auth/register", "", body3)
	assertCode(t, "register bad email", w, 400)
	fmt.Printf("[PASS] TestAuthRegister\n")
}

func TestAuthLogin(t *testing.T) {
	env := SetupTestEnv(t)

	body := []byte(`{"email":"test@test.com","password":"test123"}`)
	w := env.do("POST", "/api/v1/auth/login", "", body)
	assertCode(t, "login ok", w, 200)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]interface{})
	if data["token"] == "" {
		t.Fatal("login: token should not be empty")
	}

	body2 := []byte(`{"email":"test@test.com","password":"wrong"}`)
	w = env.do("POST", "/api/v1/auth/login", "", body2)
	assertCode(t, "login wrong password", w, 401)

	body3 := []byte(`{"email":"nonexist@example.com","password":"test"}`)
	w = env.do("POST", "/api/v1/auth/login", "", body3)
	assertCode(t, "login not found", w, 401)
	fmt.Printf("[PASS] TestAuthLogin\n")
}

package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func request(t *testing.T, api http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp := httptest.NewRecorder()
	api.ServeHTTP(resp, req)
	return resp
}

func register(t *testing.T, api http.Handler) string {
	t.Helper()
	resp := request(t, api, "POST", "/api/auth/register", `{"username":"ana","email":"ana@exemplo.com","password":"senha12345"}`, "")
	if resp.Code != http.StatusCreated {
		t.Fatalf("cadastro: status %d, corpo %s", resp.Code, resp.Body)
	}
	var data struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	return data.Token
}

func TestRegisterLoginAndProfile(t *testing.T) {
	api := SetupRouter("chave-do-teste", time.Hour)
	token := register(t, api)

	if resp := request(t, api, "GET", "/api/auth/profile", "", token); resp.Code != http.StatusOK {
		t.Errorf("perfil: esperado 200, obtido %d", resp.Code)
	}
	if resp := request(t, api, "POST", "/api/auth/login", `{"email":"ana@exemplo.com","password":"senha12345"}`, ""); resp.Code != http.StatusOK {
		t.Errorf("login: esperado 200, obtido %d", resp.Code)
	}
	if resp := request(t, api, "POST", "/api/auth/login", `{"email":"ana@exemplo.com","password":"errada"}`, ""); resp.Code != http.StatusUnauthorized {
		t.Errorf("senha errada: esperado 401, obtido %d", resp.Code)
	}
}

func TestProfileRejectsInvalidTokens(t *testing.T) {
	api := SetupRouter("chave-do-teste", time.Hour)
	register(t, api)

	tokens := map[string]string{
		"sem token":   "",
		"outra chave": register(t, SetupRouter("outra-chave", time.Hour)),
		"expirado":    register(t, SetupRouter("chave-do-teste", -time.Hour)),
	}
	for name, token := range tokens {
		t.Run(name, func(t *testing.T) {
			if resp := request(t, api, "GET", "/api/auth/profile", "", token); resp.Code != http.StatusUnauthorized {
				t.Errorf("esperado 401, obtido %d", resp.Code)
			}
		})
	}
}

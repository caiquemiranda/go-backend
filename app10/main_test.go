package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func requisitar(t *testing.T, api http.Handler, metodo, rota, corpo, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, rota, strings.NewReader(corpo))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp := httptest.NewRecorder()
	api.ServeHTTP(resp, req)
	return resp
}

func entrar(t *testing.T, api http.Handler, email, senha string) string {
	t.Helper()
	resp := requisitar(t, api, "POST", "/auth/login", `{"email":"`+email+`","senha":"`+senha+`"}`, "")
	if resp.Code != http.StatusOK {
		t.Fatalf("login de %s: status %d, corpo %s", email, resp.Code, resp.Body)
	}
	var dados struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &dados); err != nil {
		t.Fatal(err)
	}
	return dados.Token
}

func TestAcessoPorPerfil(t *testing.T) {
	api := configurarRotas()
	casos := []struct {
		email, rota string
		status      int
	}{
		{"admin@exemplo.com", "/admin", http.StatusOK},
		{"admin@exemplo.com", "/editor", http.StatusOK},
		{"editor@exemplo.com", "/admin", http.StatusForbidden},
		{"editor@exemplo.com", "/editor", http.StatusOK},
		{"usuario@exemplo.com", "/admin", http.StatusForbidden},
		{"usuario@exemplo.com", "/editor", http.StatusForbidden},
		{"usuario@exemplo.com", "/recursos", http.StatusOK},
	}
	for _, caso := range casos {
		t.Run(caso.email+caso.rota, func(t *testing.T) {
			token := entrar(t, api, caso.email, "senha123")
			if resp := requisitar(t, api, "GET", caso.rota, "", token); resp.Code != caso.status {
				t.Errorf("esperado %d, obtido %d", caso.status, resp.Code)
			}
		})
	}
}

func TestSemTokenNaoEntra(t *testing.T) {
	resp := requisitar(t, configurarRotas(), "GET", "/recursos", "", "")
	if resp.Code != http.StatusUnauthorized {
		t.Errorf("esperado 401, obtido %d", resp.Code)
	}
}

func TestSenhaErradaNaoEntra(t *testing.T) {
	resp := requisitar(t, configurarRotas(), "POST", "/auth/login", `{"email":"admin@exemplo.com","senha":"errada"}`, "")
	if resp.Code != http.StatusUnauthorized {
		t.Errorf("esperado 401, obtido %d", resp.Code)
	}
}

func TestCadastroNaoCriaAdmin(t *testing.T) {
	api := configurarRotas()
	resp := requisitar(t, api, "POST", "/auth/registro", `{"nome":"Teste","email":"novo@exemplo.com","senha":"senha12345","perfil":"admin"}`, "")
	if resp.Code != http.StatusCreated {
		t.Fatalf("cadastro: status %d, corpo %s", resp.Code, resp.Body)
	}
	token := entrar(t, api, "novo@exemplo.com", "senha12345")
	if resp := requisitar(t, api, "GET", "/admin", "", token); resp.Code != http.StatusForbidden {
		t.Errorf("esperado 403, obtido %d", resp.Code)
	}
}

// A chave antiga ficou pública no código e não pode mais assinar tokens
func TestChaveAntigaNaoValeMais(t *testing.T) {
	falso, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userId": 1, "email": "admin@exemplo.com", "role": "admin",
	}).SignedString([]byte("meu_segredo_super_secreto_123"))
	if err != nil {
		t.Fatal(err)
	}
	if resp := requisitar(t, configurarRotas(), "GET", "/admin", "", falso); resp.Code != http.StatusUnauthorized {
		t.Errorf("esperado 401, obtido %d", resp.Code)
	}
}

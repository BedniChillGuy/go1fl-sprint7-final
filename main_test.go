package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
		{"/cafe?city=moscow&count=abc", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeSearch(t *testing.T) {
	cases := []struct {
		name, city, search, want string
		wantCount                int
	}{
		{"matching substring", "moscow", "кофе", "Мир кофе,Кофе и завтраки", 2},
		{"one match", "moscow", "вилка", "Ложка и вилка", 1},
		{"no matches in Moscow", "moscow", "фасоль", "", 0},
		{"case insensitive", "moscow", "ЛОЖКА", "Ложка и вилка", 1},
		{"another city", "tula", "завтрак", "Поздний завтрак", 1},
		{"no matches", "tula", "пицца", "", 0},
		{"empty search", "tula", "", "Пир и мир,Красиво есть не запретишь,Поздний завтрак", 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			query := url.Values{"city": {tc.city}, "search": {tc.search}}
			req := httptest.NewRequest(http.MethodGet, "/cafe?"+query.Encode(), nil)
			res := httptest.NewRecorder()
			mainHandle(res, req)
			require.Equal(t, http.StatusOK, res.Code)
			body := strings.TrimSpace(res.Body.String())
			var cafes []string
			if body != "" {
				cafes = strings.Split(body, ",")
			}
			assert.Len(t, cafes, tc.wantCount)
			for _, cafe := range cafes {
				assert.True(t, strings.Contains(strings.ToLower(cafe), strings.ToLower(tc.search)), cafe)
			}
			assert.Equal(t, tc.want, body)
		})
	}
}

func TestCafeCount(t *testing.T) {
	cases := []struct {
		name, count string
		wantCount   int
		want        string
	}{
		{"one cafe", "1", 1, "Мир кофе"},
		{"two cafes", "2", 2, "Мир кофе,Сладкоежка"},
		{"zero cafes", "0", 0, ""},
		{"default count", "", 5, "Мир кофе,Сладкоежка,Кофе и завтраки,Сытый студент,Ложка и вилка"},
		{"more than available", "100", 5, "Мир кофе,Сладкоежка,Кофе и завтраки,Сытый студент,Ложка и вилка"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			query := url.Values{"city": {"moscow"}}
			if tc.count != "" {
				query.Set("count", tc.count)
			}
			res := httptest.NewRecorder()
			mainHandle(res, httptest.NewRequest(http.MethodGet, "/cafe?"+query.Encode(), nil))
			require.Equal(t, http.StatusOK, res.Code)
			body := strings.TrimSpace(res.Body.String())
			var cafes []string
			if body != "" {
				cafes = strings.Split(body, ",")
			}
			assert.Len(t, cafes, tc.wantCount)
			assert.Equal(t, tc.want, body)
		})
	}
}

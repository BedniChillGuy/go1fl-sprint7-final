package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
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
	}{
		{"matching substring", "moscow", "кофе", "Мир кофе,Кофе и завтраки"},
		{"case insensitive", "moscow", "ЛОЖКА", "Ложка и вилка"},
		{"another city", "tula", "завтрак", "Поздний завтрак"},
		{"no matches", "tula", "пицца", ""},
		{"empty search", "tula", "", "Пир и мир,Красиво есть не запретишь,Поздний завтрак"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			query := url.Values{"city": {tc.city}, "search": {tc.search}}
			req := httptest.NewRequest(http.MethodGet, "/cafe?"+query.Encode(), nil)
			res := httptest.NewRecorder()
			mainHandle(res, req)
			assert.Equal(t, http.StatusOK, res.Code)
			assert.Equal(t, tc.want, strings.TrimSpace(res.Body.String()))
		})
	}
}

func TestCafeCount(t *testing.T) {
	cases := []struct {
		name, count string
		status      int
		want        string
	}{
		{"one cafe", "1", http.StatusOK, "Мир кофе"},
		{"two cafes", "2", http.StatusOK, "Мир кофе,Сладкоежка"},
		{"zero cafes", "0", http.StatusOK, ""},
		{"default count", "", http.StatusOK, "Мир кофе,Сладкоежка,Кофе и завтраки,Сытый студент,Ложка и вилка"},
		{"more than available", "99", http.StatusOK, "Мир кофе,Сладкоежка,Кофе и завтраки,Сытый студент,Ложка и вилка"},
		{"invalid number", "abc", http.StatusBadRequest, "incorrect count"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			query := url.Values{"city": {"moscow"}}
			if tc.count != "" {
				query.Set("count", tc.count)
			}
			res := httptest.NewRecorder()
			mainHandle(res, httptest.NewRequest(http.MethodGet, "/cafe?"+query.Encode(), nil))
			assert.Equal(t, tc.status, res.Code)
			assert.Equal(t, tc.want, strings.TrimSpace(res.Body.String()))
		})
	}
}

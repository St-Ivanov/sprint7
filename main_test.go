package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var city []string = []string{
	"moscow",
	"tula",
}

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

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	testSlises := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, 100},
	}
	for _, v := range city {
		for _, value := range testSlises {
			// Формируем URL.
			url := fmt.Sprintf("/cafe?city=%s&count=%d", v, value.count)

			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", url, nil)

			handler.ServeHTTP(response, req)

			// Проверяем код статуса.
			require.Equal(t, http.StatusOK, response.Code)

			// Если указали больше, чем возможно получить, то обновляем требуемое на возможное.
			if k := len(cafeList[v]); value.want > k {
				value.want = k
			}
			splitResponse := strings.Split(response.Body.String(), ",")
			countResponse := len(splitResponse)
			if splitResponse[0] == "" && countResponse == 1 {
				countResponse = 0
			}
			// Проверяем итоговое количество.
			assert.Equal(t, value.want, countResponse)
		}
	}
}

// Функция для нахождения требуемого значения.
func wantCountSearch(s string, search string) int {
	s = strings.ToLower(s)
	data := strings.Split(s, ",")
	if data[0] == "" && len(data) == 1 {
		return 0
	}
	count := 0
	for _, v := range data {
		if strings.Contains(v, search) {
			count++
		}
	}
	return count
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	testSlises := []string{
		"фасоль",
		"кофе",
		"вилка",
		"ко",
		"в",
		"жк",
	}
	for _, v := range city {
		// Формируем URL для всего списка кафе города.
		url := fmt.Sprintf("/cafe?city=%s", v)

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		s := response.Body.String()

		for _, search := range testSlises {
			// Получаем сколько должен вернуть сервер кафе.
			want := wantCountSearch(s, search)
			// Формируем URL для списка кафе города по search.
			url = fmt.Sprintf("/cafe?city=%s&search=%s", v, search)

			responseSearch := httptest.NewRecorder()
			reqSearch := httptest.NewRequest("GET", url, nil)

			handler.ServeHTTP(responseSearch, reqSearch)

			require.Equal(t, http.StatusOK, response.Code)

			data := strings.Split(responseSearch.Body.String(), ",")

			count := 0

			if data[0] != "" {
				for _, value := range data {
					assert.True(t, strings.Contains(strings.ToLower(value), search))
					count++
				}
			}
			assert.Equal(t, want, count)
		}
	}
}

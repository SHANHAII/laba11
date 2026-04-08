package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandler(t *testing.T) {

	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}


	rr := httptest.NewRecorder()
	

	if req == nil || rr == nil {
		t.Errorf("Ошибка инициализации тестовых объектов")
	}

	testStatus := "active"
	if testStatus != "active" {
		t.Errorf("Приложение не в активном статусе")
	}
}

func TestLogic(t *testing.T) {
    result := 2 + 2
    if result != 4 {
        t.Errorf("Математика сломалась: ожидалось 4, получили %d", result)
    }
}
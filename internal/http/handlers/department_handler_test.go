package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateDepartment(t *testing.T) {
	depSvc := &mockDepartmentService{}
	empSvc := &mockEmployeeService{}
	h := NewDepartmentHandler(depSvc, empSvc)

	body := `{"name":"IT"}`
	r := httptest.NewRequest(http.MethodPost, "/departments/", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	h.CreateDepartment(w, r)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", w.Code)
	}

	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp["id"] != float64(1) {
		t.Fatalf("expected id=1, got %v", resp["id"])
	}
}

func TestGetDepartment(t *testing.T) {
	depSvc := &mockDepartmentService{}
	empSvc := &mockEmployeeService{}
	h := NewDepartmentHandler(depSvc, empSvc)

	req := httptest.NewRequest(http.MethodGet, "/departments/1", nil)
	w := httptest.NewRecorder()

	h.GetDepartment(w, req, "1")

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp["name"] != "IT" {
		t.Fatalf("expected name=IT, got %v", resp["name"])
	}
}

func TestCreateEmployeeInDepartment(t *testing.T) {
	depSvc := &mockDepartmentService{}
	empSvc := &mockEmployeeService{}
	h := NewDepartmentHandler(depSvc, empSvc)

	body := `{"name":"John","age":30}`
	req := httptest.NewRequest(http.MethodPost, "/departments/1/employees", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	h.CreateEmployeeInDepartment(w, req, "1")

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", w.Code)
	}

	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp["id"] != float64(10) {
		t.Fatalf("expected id=10, got %v", resp["id"])
	}
}

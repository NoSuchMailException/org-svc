package handlers

import (
	"encoding/json"
	"example/org-svc/internal/service"
	"net/http"
	"strconv"
	"time"
)

type DepartmentHandler struct {
	depService service.DepartmentService
	empService service.EmployeeService
}

func NewDepartmentHandler(
	dep service.DepartmentService,
	emp service.EmployeeService,
) *DepartmentHandler {
	return &DepartmentHandler{
		depService: dep,
		empService: emp,
	}
}

type CreateDepartmentRequest struct {
	Name     string `json:"name"`
	ParentID *int   `json:"parent_id"`
}

func (h *DepartmentHandler) CreateDepartment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateDepartmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	dep, err := h.depService.CreateDepartment(req.Name, req.ParentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(dep)
}

func (h *DepartmentHandler) GetDepartment(w http.ResponseWriter, r *http.Request, idStr string) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid department id", http.StatusBadRequest)
		return
	}

	depth := 1
	if d := r.URL.Query().Get("depth"); d != "" {
		if v, err := strconv.Atoi(d); err == nil {
			depth = v
		}
	}

	includeEmployees := true
	if v := r.URL.Query().Get("include_employees"); v != "" {
		b, err := strconv.ParseBool(v)
		if err == nil {
			includeEmployees = b
		}
	}

	depTree, err := h.depService.GetDepartment(id, depth, includeEmployees)
	if err != nil {
		http.Error(w, "department not found", http.StatusNotFound)
		return
	}

	_ = json.NewEncoder(w).Encode(depTree)
}

type UpdateDepartmentRequest struct {
	Name     *string `json:"name"`
	ParentID *int    `json:"parent_id"`
}

func (h *DepartmentHandler) UpdateDepartment(w http.ResponseWriter, r *http.Request, idStr string) {
	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid department id", http.StatusBadRequest)
		return
	}

	var req UpdateDepartmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	dep, err := h.depService.UpdateDepartment(id, req.Name, req.ParentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_ = json.NewEncoder(w).Encode(dep)
}

func (h *DepartmentHandler) DeleteDepartment(w http.ResponseWriter, r *http.Request, idStr string) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid department id", http.StatusBadRequest)
		return
	}

	q := r.URL.Query()
	mode := q.Get("mode")
	if mode != "cascade" && mode != "reassign" {
		http.Error(w, "invalid mode", http.StatusBadRequest)
		return
	}

	var reassignTo *int
	if mode == "reassign" {
		v := q.Get("reassign_to_department_id")
		if v == "" {
			http.Error(w, "reassign_to_department_id is required when mode=reassign", http.StatusBadRequest)
			return
		}
		depID, err := strconv.Atoi(v)
		if err != nil {
			http.Error(w, "invalid reassign_to_department_id", http.StatusBadRequest)
			return
		}
		reassignTo = &depID
	}

	if err := h.depService.DeleteDepartment(id, mode, reassignTo); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type CreateEmployeeRequest struct {
	FullName string     `json:"full_name"`
	Position string     `json:"position"`
	HiredAt  *time.Time `json:"hired_at"`
}

func (h *DepartmentHandler) CreateEmployeeInDepartment(w http.ResponseWriter, r *http.Request, idStr string) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	depID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid department id", http.StatusBadRequest)
		return
	}

	var req CreateEmployeeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	emp, err := h.empService.CreateEmployee(req.FullName, req.Position, depID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(emp)
}

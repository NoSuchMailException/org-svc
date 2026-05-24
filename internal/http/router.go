package http

import (
	"example/org-svc/internal/http/handlers"
	"net/http"
	"strings"
)

func RegisterRoutes(depHandler *handlers.DepartmentHandler) {
	http.HandleFunc("/departments/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/departments/")

		if path == "" {
			switch r.Method {
			case http.MethodPost:
				depHandler.CreateDepartment(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}

		parts := strings.Split(strings.TrimSuffix(path, "/"), "/")

		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				depHandler.GetDepartment(w, r, parts[0])
			case http.MethodPatch:
				depHandler.UpdateDepartment(w, r, parts[0])
			case http.MethodDelete:
				depHandler.DeleteDepartment(w, r, parts[0])
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}

		if len(parts) == 2 && parts[1] == "employees" {
			if r.Method == http.MethodPost {
				depHandler.CreateEmployeeInDepartment(w, r, parts[0])
				return
			}
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		http.Error(w, "not found", http.StatusNotFound)
	})
}

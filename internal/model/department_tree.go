package model

import "time"

type DepartmentTree struct {
	ID        int               `json:"id"`
	Name      string            `json:"name"`
	ParentID  *int              `json:"parent_id"`
	CreatedAt time.Time         `json:"created_at"`
	Employees []Employee        `json:"employees,omitempty"`
	Children  []*DepartmentTree `json:"children,omitempty"`
}

package model

import "time"

type Department struct {
	ID        int       `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:200;not null" json:"name"`
	ParentID  *int      `json:"parent_id"` // nullable FK
	CreatedAt time.Time `json:"created_at"`

	// Relations
	Employees []Employee   `gorm:"foreignKey:DepartmentID" json:"employees,omitempty"`
	Children  []Department `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}

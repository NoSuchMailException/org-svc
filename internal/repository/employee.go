package repository

import (
	"example/org-svc/internal/db"
	"example/org-svc/internal/logger"
)

type Employee struct {
	ID           int    `gorm:"primaryKey"`
	FullName     string `gorm:"size:200;not null"`
	DepartmentID int    `gorm:"not null"`
}

type EmployeeRepository struct{}

func NewEmployeeRepository() *EmployeeRepository {
	return &EmployeeRepository{}
}

func (r *EmployeeRepository) Create(emp *Employee) error {
	result := db.DB.Create(emp)
	if result.Error != nil {
		logger.Log.Error("failed to create employee", "error", result.Error)
		return result.Error
	}

	logger.Log.Info("employee created", "id", emp.ID)
	return nil
}

func (r *EmployeeRepository) GetAll() ([]Employee, error) {
	var emps []Employee
	result := db.DB.Find(&emps)
	if result.Error != nil {
		logger.Log.Error("failed to get employees", "error", result.Error)
		return nil, result.Error
	}

	return emps, nil
}

func (r *EmployeeRepository) GetByID(id int) (*Employee, error) {
	var emp Employee
	result := db.DB.First(&emp, id)
	if result.Error != nil {
		logger.Log.Error("failed to get employee", "id", id, "error", result.Error)
		return nil, result.Error
	}

	return &emp, nil
}

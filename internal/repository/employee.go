package repository

import (
	"example/org-svc/internal/db"
	"example/org-svc/internal/logger"
	"example/org-svc/internal/model"

	"gorm.io/gorm"
)

type Employee struct {
	ID           int    `gorm:"primaryKey"`
	FullName     string `gorm:"size:200;not null"`
	DepartmentID int    `gorm:"not null"`
}

type EmployeeRepository struct {
	db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) *EmployeeRepository {
	return &EmployeeRepository{
		db: db,
	}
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

func (r *EmployeeRepository) GetByDepartmentID(depID int) ([]model.Employee, error) {
	var employee []model.Employee
	result := r.db.
		Where("department_id = ?", depID).
		Order("created_at ASC").
		Find(&employee)

	if result.Error != nil {
		logger.Log.Error("failed to get employees by department", "department_id", depID, "error", result.Error)
		return nil, result.Error
	}

	return employee, nil
}

func (r *EmployeeRepository) DeleteByDepartmentID(depID int) error {
	return r.db.Where("department_id = ?", depID).Delete(&model.Employee{}).Error
}

func (r *EmployeeRepository) ReassignEmployees(from, to int) error {
	return r.db.Model(&model.Employee{}).
		Where("department_id = ?", from).
		Update("department_id = ?", to).Error
}

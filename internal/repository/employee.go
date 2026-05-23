package repository

import (
	"example/org-svc/internal/logger"
	"example/org-svc/internal/model"

	"gorm.io/gorm"
)

type EmployeeRepository struct {
	db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) *EmployeeRepository {
	return &EmployeeRepository{
		db: db,
	}
}

func (r *EmployeeRepository) Create(emp *model.Employee) error {
	result := r.db.Create(emp)
	if result.Error != nil {
		logger.Log.Error("failed to create employee", "error", result.Error)
		return result.Error
	}

	logger.Log.Info("employee created", "id", emp.ID)
	return nil
}

func (r *EmployeeRepository) GetAll() ([]model.Employee, error) {
	var emps []model.Employee
	result := r.db.Find(&emps)
	if result.Error != nil {
		logger.Log.Error("failed to get employees", "error", result.Error)
		return nil, result.Error
	}

	return emps, nil
}

func (r *EmployeeRepository) GetByID(id int) (*model.Employee, error) {
	var emp model.Employee
	result := r.db.First(&emp, id)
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

func (r *EmployeeRepository) Update(emp *model.Employee) error {
	return r.db.Model(&model.Employee{}).
		Where("id = ?", emp.ID).
		Updates(map[string]any{
			"full_name":     emp.FullName,
			"position":      emp.Position,
			"department_id": emp.DepartmentID,
		}).Error
}

func (r *EmployeeRepository) Delete(id int) error {
	return r.db.Delete(&model.Employee{}, id).Error
}

func (r *EmployeeRepository) DeleteByDepartmentID(depID int) error {
	return r.db.Where("department_id = ?", depID).Delete(&model.Employee{}).Error
}

func (r *EmployeeRepository) ReassignEmployees(from, to int) error {
	return r.db.Model(&model.Employee{}).
		Where("department_id = ?", from).
		Update("department_id = ?", to).Error
}

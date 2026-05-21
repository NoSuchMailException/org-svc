package repository

import (
	"example/org-svc/internal/db"
	"example/org-svc/internal/logger"
)

type Department struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"size:255;not null"`
}

type DepartmentRepository struct{}

func NewDepartmentRepository() *DepartmentRepository {
	return &DepartmentRepository{}
}

func (r *DepartmentRepository) Create(dep *Department) error {
	result := db.DB.Create(dep)
	if result.Error != nil {
		logger.Log.Error("failed to create department", "error", result.Error)
		return result.Error
	}

	logger.Log.Info("department created", "id", dep.ID)
	return nil
}

func (r *DepartmentRepository) GetAll() ([]Department, error) {
	var deps []Department
	result := db.DB.Find(&deps)
	if result.Error != nil {
		logger.Log.Error("failed to get departments", "error", result.Error)
		return nil, result.Error
	}

	return deps, nil
}

func (r *DepartmentRepository) GetByID(id uint) (*Department, error) {
	var dep Department
	result := db.DB.First(&dep, id)
	if result.Error != nil {
		logger.Log.Error("failed to get department", "id", id, "error", result.Error)
		return nil, result.Error
	}

	return &dep, nil
}

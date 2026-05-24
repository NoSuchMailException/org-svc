package repository

import (
	"example/org-svc/internal/logger"
	"example/org-svc/internal/model"

	"gorm.io/gorm"
)

type DepartmentRepository struct {
	db *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) *DepartmentRepository {
	return &DepartmentRepository{db: db}
}

func (r *DepartmentRepository) Create(dep *model.Department) error {
	result := r.db.Create(dep)
	if result.Error != nil {
		logger.Log.Error("failed to create department", "error", result.Error)
		return result.Error
	}

	logger.Log.Info("department created", "id", dep.ID)
	return nil
}

func (r *DepartmentRepository) GetAll() ([]model.Department, error) {
	var deps []model.Department
	result := r.db.Find(&deps)
	if result.Error != nil {
		logger.Log.Error("failed to get departments", "error", result.Error)
		return nil, result.Error
	}

	return deps, nil
}

func (r *DepartmentRepository) GetByID(id int) (*model.Department, error) {
	var dep model.Department
	result := r.db.First(&dep, id)
	if result.Error != nil {
		logger.Log.Error("failed to get department", "id", id, "error", result.Error)
		return nil, result.Error
	}

	return &dep, nil
}

func (r *DepartmentRepository) Delete(id int) error {
	return r.db.Delete(&model.Department{}, id).Error
}

func (r *DepartmentRepository) ExistsByName(name string, parentID *int, excludeID *int) (bool, error) {
	query := r.db.Model(&model.Department{}).Where("name = ?", name)

	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}

	if excludeID != nil {
		query = query.Where("id <> ?", *excludeID)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *DepartmentRepository) GetChildren(parentID int) ([]model.Department, error) {
	var children []model.Department
	result := r.db.
		Where("parent_id = ?", parentID).
		Order("id ASC").
		Find(&children)
	if result.Error != nil {
		logger.Log.Error("failed to get child departments", "parent_id", parentID, "error", result.Error)
		return nil, result.Error
	}

	return children, nil
}

func (r *DepartmentRepository) Update(dep *model.Department) error {
	result := r.db.Model(dep).Updates(map[string]any{
		"name":      dep.Name,
		"parent_id": dep.ParentID,
	})

	if result.Error != nil {
		logger.Log.Error(
			"failed to update department",
			"id", dep.ID,
			"name", dep.Name,
			"parent_id", dep.ParentID,
			"error", result.Error,
		)
		return result.Error
	}

	return nil
}

func (r *DepartmentRepository) IsDescendant(candidateID, rootID int) (bool, error) {
	current := candidateID

	for {
		dep, err := r.GetByID(current)
		if err != nil {
			return false, err
		}

		if dep.ParentID == nil {
			return false, nil
		}

		if *dep.ParentID == rootID {
			return true, nil
		}

		current = *dep.ParentID
	}
}

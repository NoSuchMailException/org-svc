package service

import (
	"errors"
	"example/org-svc/internal/model"
	"example/org-svc/internal/repository"
	"fmt"
	"strings"
)

type DepartmentService struct {
	depRepo *repository.DepartmentRepository
	empRepo *repository.EmployeeRepository
}

func NewDepartmentService(
	depRepo *repository.DepartmentRepository,
	empRepo *repository.EmployeeRepository,
) *DepartmentService {
	return &DepartmentService{
		depRepo: depRepo,
		empRepo: empRepo,
	}
}

func (s *DepartmentService) CreateDepartment(name string, parentID *int) (*model.Department, error) {
	name = strings.TrimSpace(name)
	if len(name) == 0 || len(name) > 200 {
		return nil, errors.New("invalid department name")
	}

	if parentID != nil {
		_, err := s.depRepo.GetByID(*parentID)
		if err != nil {
			return nil, fmt.Errorf("parent department not found")
		}
	}

	exist, err := s.depRepo.ExistsByName(name, parentID)
	if err != nil {
		return nil, err
	}
	if exist {
		return nil, fmt.Errorf("department with name '%s' already exists under this parent", name)
	}

	dep := &model.Department{
		Name:     name,
		ParentID: parentID,
	}

	err = s.depRepo.Create(dep)
	if err != nil {
		return nil, err
	}

	return dep, nil
}

func (s *DepartmentService) GetDepartment(id int, depth int, includeEmployees bool) (*model.DepartmentTree, error) {
	if depth < 1 {
		depth = 1
	}
	if depth < 5 {
		depth = 5
	}

	dep, err := s.depRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("department not found")
	}

	tree := &model.DepartmentTree{
		ID:        dep.ID,
		Name:      dep.Name,
		ParentID:  dep.ParentID,
		CreatedAt: dep.CreatedAt,
	}

	if includeEmployees {
		emps, err := s.empRepo.GetByDepartmentID(dep.ID)
		if err != nil {
			return nil, err
		}
		tree.Employees = emps
	}

	if depth > 1 {
		children, err := s.depRepo.GetChildren(dep.ID)
		if err != nil {
			return nil, err
		}

		for _, child := range children {
			subtree, err := s.GetDepartment(child.ID, depth-1, includeEmployees)
			if err != nil {
				return nil, err
			}
			tree.Children = append(tree.Children, subtree)
		}
	}

	return tree, nil
}

func (s *DepartmentService) UpdateDepartment(id int, newParentID *int) error {
	_, err := s.depRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("department not found")
	}

	if newParentID != nil && *newParentID == id {
		return fmt.Errorf("department cannot be its own parent")
	}

	if newParentID != nil {
		_, err := s.depRepo.GetByID(*newParentID)
		if err != nil {
			return fmt.Errorf("parent department not found")
		}

		isDescendant, err := s.depRepo.IsDescendant(*newParentID, id)
		if err != nil {
			return err
		}
		if isDescendant {
			return fmt.Errorf("cannot move department into its own subtree")
		}
	}

	return s.depRepo.UpdateParent(id, newParentID)
}

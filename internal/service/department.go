package service

import (
	"example/org-svc/internal/model"
	"example/org-svc/internal/repository"
	"example/org-svc/internal/validator"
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
	validateName, err := validator.ValidateTextField(name, "department name")
	if err != nil {
		return nil, err
	}

	if parentID != nil {
		_, err := s.depRepo.GetByID(*parentID)
		if err != nil {
			return nil, fmt.Errorf("parent department not found")
		}
	}

	exist, err := s.depRepo.ExistsByName(validateName, parentID, nil)
	if err != nil {
		return nil, err
	}
	if exist {
		return nil, fmt.Errorf("department with name '%s' already exists under this parent", validateName)
	}

	dep := &model.Department{
		Name:     validateName,
		ParentID: parentID,
	}

	if err = s.depRepo.Create(dep); err != nil {
		return nil, err
	}

	return dep, nil
}

func (s *DepartmentService) GetDepartment(id int, depth int, includeEmployees bool) (*model.DepartmentTree, error) {
	if depth < 1 {
		depth = 1
	}
	if depth > 5 {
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

func (s *DepartmentService) UpdateDepartment(id int, newName *string, newParentID *int) (*model.Department, error) {
	dep, err := s.depRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("department not found")
	}

	if newName != nil {
		validated, err := validator.ValidateTextField(*newName, "department name")
		if err != nil {
			return nil, err
		}

		targetParent := dep.ParentID
		if newParentID != nil {
			targetParent = newParentID
		}

		exists, err := s.depRepo.ExistsByName(validated, targetParent, &dep.ID)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("department with this name already exists")
		}

		dep.Name = validated
	}

	if newParentID != nil {
		if *newParentID == id {
			return nil, fmt.Errorf("department cannot be its own parent")
		}

		if _, err := s.depRepo.GetByID(*newParentID); err != nil {
			return nil, fmt.Errorf("parent department not found")
		}

		isDescendant, err := s.depRepo.IsDescendant(*newParentID, id)
		if err != nil {
			return nil, err
		}
		if isDescendant {
			return nil, fmt.Errorf("cannot move department into its own subtree")
		}

		dep.ParentID = newParentID
	}

	if err := s.depRepo.Update(dep); err != nil {
		return nil, err
	}

	return dep, nil
}

func (s *DepartmentService) DeleteDepartment(id int, mode string, reassignTo *int) error {
	if _, err := s.depRepo.GetByID(id); err != nil {
		return fmt.Errorf("department not found")
	}

	mode = strings.ToLower(mode)
	switch mode {
	case "cascade":
		return s.depRepo.Delete(id)

	case "reassign":
		if reassignTo == nil {
			return fmt.Errorf("reassign_to_department_id is required when mode=reassign")
		}

		if *reassignTo == id {
			return fmt.Errorf("cannot reassign employees to the same department being deleted")
		}

		if _, err := s.depRepo.GetByID(*reassignTo); err != nil {
			return fmt.Errorf("reassign department not found")
		}

		isDesc, err := s.depRepo.IsDescendant(*reassignTo, id)
		if err != nil {
			return err
		}
		if isDesc {
			return fmt.Errorf("cannot reassign employees to a descendant department")
		}

		return s.deleteReassign(id, *reassignTo)
	default:
		return fmt.Errorf("invalid mode: %s", mode)
	}
}

func (s *DepartmentService) deleteReassign(id, target int) error {
	if err := s.empRepo.ReassignEmployees(id, target); err != nil {
		return err
	}
	return s.depRepo.Delete(id)
}

package service

import (
	"example/org-svc/internal/model"
	"example/org-svc/internal/repository"
	"example/org-svc/internal/validator"
	"fmt"
)

type EmployeeService struct {
	empRepo *repository.EmployeeRepository
	depRepo *repository.DepartmentRepository
}

func NewEmployeeService(
	empRepo *repository.EmployeeRepository,
	depRepo *repository.DepartmentRepository,
) *EmployeeService {
	return &EmployeeService{
		empRepo: empRepo,
		depRepo: depRepo,
	}
}

func (s *EmployeeService) CreateEmployee(fullName string, position string, departmentID int) (*model.Employee, error) {
	validatedName, err := validator.ValidateTextField(fullName, "employee full name")
	if err != nil {
		return nil, err
	}
	validatedPosition, err := validator.ValidateTextField(position, "employee position")
	if err != nil {
		return nil, err
	}

	if _, err := s.depRepo.GetByID(departmentID); err != nil {
		return nil, fmt.Errorf("department not found")
	}

	emp := &model.Employee{
		FullName:     validatedName,
		Position:     validatedPosition,
		DepartmentID: departmentID,
	}

	if err := s.empRepo.Create(emp); err != nil {
		return nil, err
	}

	return emp, nil
}

func (s *EmployeeService) GetEmployee(id int) (*model.Employee, error) {
	emp, err := s.empRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("employee not found")
	}
	return emp, nil
}

func (s *EmployeeService) UpdateEmployee(
	id int,
	fullName *string,
	position *string,
	departmentID *int,
) error {
	emp, err := s.empRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("employee not found")
	}

	if fullName != nil {
		val, err := validator.ValidateTextField(*fullName, "employee full name")
		if err != nil {
			return err
		}
		emp.FullName = val
	}

	if position != nil {
		val, err := validator.ValidateTextField(*position, "employee position")
		if err != nil {
			return err
		}
		emp.Position = val
	}

	if departmentID != nil {
		if _, err := s.depRepo.GetByID(*departmentID); err != nil {
			return fmt.Errorf("department not found")
		}
		emp.DepartmentID = *departmentID
	}

	return s.empRepo.Update(emp)
}

func (s *EmployeeService) DeleteEmployee(id int) error {
	if _, err := s.empRepo.GetByID(id); err != nil {
		return fmt.Errorf("employee not found")
	}
	return s.empRepo.Delete(id)
}

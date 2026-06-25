package services

import (
	"ascii-org-platform/internal/models"
	"ascii-org-platform/internal/repository"
	"errors"
	"strings"
)

type DepartmentService struct {
	repo *repository.DepartmentRepository
}

func NewDepartmentService(
	repo *repository.DepartmentRepository,
) *DepartmentService {

	return &DepartmentService{
		repo: repo,
	}
}

func (s *DepartmentService) CreateDepartment(
	department models.Department,
) error {

	department.Name = strings.TrimSpace(department.Name)

	if department.Name == "" {
		return errors.New("department name cannot be empty")
	}

	return s.repo.CreateDepartment(department)
}

func (s *DepartmentService) GetAllDepartments() (
	[]models.Department,
	error,
) {
	return s.repo.GetAllDepartments()
}
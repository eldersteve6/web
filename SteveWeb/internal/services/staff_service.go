package services

import (
	"ascii-org-platform/internal/models"
	"ascii-org-platform/internal/repository"
)

type StaffService struct {
	repo *repository.StaffRepository
}

func NewStaffService(repo *repository.StaffRepository) *StaffService {
	return &StaffService{
		repo: repo,
	}
}

// =======================
// GET STAFF (WITH SEARCH)
// =======================
func (s *StaffService) GetStaff(query string) ([]models.Staff, error) {

	if query != "" {
		return s.repo.SearchStaff(query)
	}

	return s.repo.GetAllStaff()
}

// =======================
// GET ALL STAFF
// =======================
func (s *StaffService) GetAllStaff() ([]models.Staff, error) {
	return s.repo.GetAllStaff()
}

// =======================
// GET STAFF BY ID
// =======================
func (s *StaffService) GetStaffByID(id string) (models.Staff, error) {
	return s.repo.GetStaffByID(id)
}

// =======================
// CREATE STAFF
// =======================
func (s *StaffService) CreateStaff(staff models.Staff) error {
	return s.repo.CreateStaff(staff)
}

// =======================
// UPDATE STAFF
// =======================
func (s *StaffService) UpdateStaff(staff models.Staff) error {
	return s.repo.UpdateStaff(staff)
}

// =======================
// DELETE STAFF
// =======================
func (s *StaffService) DeleteStaff(id string) error {
	return s.repo.DeleteStaff(id)
}

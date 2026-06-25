package repository

import (
	"database/sql"

	"ascii-org-platform/internal/models"
)

type StaffRepository struct {
	db *sql.DB
}

func NewStaffRepository(db *sql.DB) *StaffRepository {
	return &StaffRepository{
		db: db,
	}
}

// =======================
// GET ALL STAFF
// =======================
func (r *StaffRepository) GetAllStaff() ([]models.Staff, error) {

	rows, err := r.db.Query(`
		SELECT s.id,
		       s.first_name,
		       s.last_name,
		       s.date_of_birth,
		       s.state,
		       s.lga,
		       s.education_level,
		       s.photo_url,
		       d.name
		FROM staff s
		LEFT JOIN departments d
		ON s.department_id = d.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var staffList []models.Staff

	for rows.Next() {
		var s models.Staff

		err := rows.Scan(
			&s.ID,
			&s.FirstName,
			&s.LastName,
			&s.DateOfBirth,
			&s.State,
			&s.LGA,
			&s.EducationLevel,
			&s.PhotoURL,
			&s.DepartmentName,
		)
		if err != nil {
			return nil, err
		}

		staffList = append(staffList, s)
	}

	return staffList, nil
}

// =======================
// SEARCH STAFF
// =======================
func (r *StaffRepository) SearchStaff(query string) ([]models.Staff, error) {

	rows, err := r.db.Query(`
		SELECT s.id,
		       s.first_name,
		       s.last_name,
		       s.date_of_birth,
		       s.state,
		       s.lga,
		       s.education_level,
		       s.photo_url,
		       d.name
		FROM staff s
		LEFT JOIN departments d
		ON s.department_id = d.id
		WHERE s.first_name LIKE ? OR s.last_name LIKE ?
	`, "%"+query+"%", "%"+query+"%")

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var staffList []models.Staff

	for rows.Next() {
		var s models.Staff

		err := rows.Scan(
			&s.ID,
			&s.FirstName,
			&s.LastName,
			&s.DateOfBirth,
			&s.State,
			&s.LGA,
			&s.EducationLevel,
			&s.PhotoURL,
			&s.DepartmentName,
		)
		if err != nil {
			return nil, err
		}

		staffList = append(staffList, s)
	}

	return staffList, nil
}

// =======================
// GET STAFF BY ID
// =======================
func (r *StaffRepository) GetStaffByID(id string) (models.Staff, error) {

	var s models.Staff

	err := r.db.QueryRow(`
		SELECT id, first_name, last_name, date_of_birth,
		       state, lga, education_level
		FROM staff
		WHERE id = ?
	`, id).Scan(
		&s.ID,
		&s.FirstName,
		&s.LastName,
		&s.DateOfBirth,
		&s.State,
		&s.LGA,
		&s.EducationLevel,
	)

	return s, err
}

// =======================
// CREATE STAFF
// =======================
func (r *StaffRepository) CreateStaff(s models.Staff) error {

	_, err := r.db.Exec(`
		INSERT INTO staff (
			employee_number, first_name, middle_name, last_name,
			gender, date_of_birth, nationality,
			state, lga, address,
			phone_number, email,
			education_level, department_id,
			employment_date, photo_url
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		s.EmployeeNumber,
		s.FirstName,
		s.MiddleName,
		s.LastName,
		s.Gender,
		s.DateOfBirth,
		s.Nationality,
		s.State,
		s.LGA,
		s.Address,
		s.PhoneNumber,
		s.Email,
		s.EducationLevel,
		s.DepartmentID,
		s.EmploymentDate,
		s.PhotoURL,
	)

	return err
}

// =======================
// UPDATE STAFF
// =======================
func (r *StaffRepository) UpdateStaff(s models.Staff) error {

	_, err := r.db.Exec(`
		UPDATE staff SET
			employee_number=?,
			first_name=?,
			middle_name=?,
			last_name=?,
			gender=?,
			date_of_birth=?,
			nationality=?,
			state=?,
			lga=?,
			address=?,
			phone_number=?,
			email=?,
			education_level=?,
			department_id=?,
			employment_date=?,
			photo_url=?
		WHERE id=?
	`,
		s.EmployeeNumber,
		s.FirstName,
		s.MiddleName,
		s.LastName,
		s.Gender,
		s.DateOfBirth,
		s.Nationality,
		s.State,
		s.LGA,
		s.Address,
		s.PhoneNumber,
		s.Email,
		s.EducationLevel,
		s.DepartmentID,
		s.EmploymentDate,
		s.PhotoURL,
		s.ID,
	)

	return err
}

// =======================
// DELETE STAFF
// =======================
func (r *StaffRepository) DeleteStaff(id string) error {

	_, err := r.db.Exec(`
		DELETE FROM staff
		WHERE id = ?
	`, id)

	return err
}

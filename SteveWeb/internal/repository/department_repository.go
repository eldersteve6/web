package repository

import (
	"database/sql"

	"ascii-org-platform/internal/models"
)

type DepartmentRepository struct {
	db *sql.DB
}

func NewDepartmentRepository(db *sql.DB) *DepartmentRepository {
	return &DepartmentRepository{
		db: db,
	}
}

// Create Department
func (r *DepartmentRepository) CreateDepartment(
	department models.Department,
) error {

	query := `
	INSERT INTO departments (name)
	VALUES (?)
	`

	_, err := r.db.Exec(query, department.Name)

	return err
}

// Get All Departments
// Get All Departments
func (r *DepartmentRepository) GetAllDepartments() (
    []models.Department,
    error,
) {

    query := `
    SELECT id, name, created_at
    FROM departments
    ORDER BY id DESC
    `

    rows, err := r.db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var departments []models.Department

    for rows.Next() {

        var department models.Department

        err := rows.Scan(
            &department.ID,
            &department.Name,
            &department.CreatedAt,
        )

        if err != nil {
            return nil, err
        }

        departments = append(departments, department)
    }

    return departments, nil
}
	
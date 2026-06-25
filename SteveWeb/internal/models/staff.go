package models

import "time"

type Staff struct {
	ID int `json:"id"`

	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	MiddleName string `json:"middle_name"`

	Gender string `json:"gender"`

	DateOfBirth string `json:"date_of_birth"`

	Nationality string `json:"nationality"`
	State       string `json:"state"`
	LGA         string `json:"lga"`
	Address     string `json:"address"`

	PhoneNumber string `json:"phone_number"`
	Email       string `json:"email"`

	EducationLevel string `json:"education_level"`

	DepartmentID int `json:"department_id"`

	DepartmentName string `json:"department_name"`

	PhotoURL string `json:"photo_url"`

	EmploymentDate string `json:"employment_date"`
	EmployeeNumber string `json:"employee_number"`

	CreatedAt time.Time `json:"created_at"`
}

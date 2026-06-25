package handlers

import (
	"encoding/json"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"ascii-org-platform/internal/models"
	"ascii-org-platform/internal/services"
)

type StaffHandler struct {
	service           *services.StaffService
	departmentService *services.DepartmentService
	tmpl              *template.Template
}

func NewStaffHandler(
	service *services.StaffService,
	departmentService *services.DepartmentService,
) *StaffHandler {

	tmpl := template.Must(
		template.ParseGlob("web/templates/*.html"),
	)

	return &StaffHandler{
		service:           service,
		departmentService: departmentService,
		tmpl:              tmpl,
	}
}

// =======================
// STAFF NEW PAGE
// =======================
func (h *StaffHandler) StaffNewPage(
	w http.ResponseWriter,
	r *http.Request,
) {

	if h.tmpl == nil {
		http.Error(w, "Template is nil", http.StatusInternalServerError)
		return
	}

	departments, err := h.departmentService.GetAllDepartments()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = h.tmpl.ExecuteTemplate(
		w,
		"staff_new.html",
		departments,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// =======================
// STAFF LIST PAGE (WITH SEARCH)
// =======================
func (h *StaffHandler) StaffListPage(
	w http.ResponseWriter,
	r *http.Request,
) {

	query := r.URL.Query().Get("q")

	staffs, err := h.service.GetStaff(query)
	if err != nil {
		http.Error(
			w,
			"Failed to fetch staff",
			http.StatusInternalServerError,
		)
		return
	}

	// DEBUG
	for _, s := range staffs {
		log.Println(
			"STAFF:",
			s.FirstName,
			"PHOTO:",
			s.PhotoURL,
		)
	}

	err = h.tmpl.ExecuteTemplate(
		w,
		"staff_list.html",
		staffs,
	)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}
}

// =======================
// EDIT PAGE
// =======================
func (h *StaffHandler) EditStaffPage(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")

	staff, err := h.service.GetStaffByID(id)
	if err != nil {
		http.Error(w, "Staff not found", http.StatusNotFound)
		return
	}

	err = h.tmpl.ExecuteTemplate(w, "staff_edit.html", staff)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// =======================
// CREATE STAFF
// =======================
func (h *StaffHandler) CreateStaff(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.ParseMultipartForm(10 << 20)

	// DEBUG
	log.Println("Employee Number:", r.FormValue("employee_number"))
	log.Println("First Name:", r.FormValue("first_name"))

	var imagePath string

	file, handler, err := r.FormFile("photo")
	if err == nil {
		defer file.Close()

		os.MkdirAll("web/static/uploads", os.ModePerm)

		filePath := "web/static/uploads/" + handler.Filename
		imagePath = "/static/uploads/" + handler.Filename

		dst, err := os.Create(filePath)
		if err == nil {
			defer dst.Close()
			io.Copy(dst, file)
		}
	}

	departmentID, _ := strconv.Atoi(r.FormValue("department_id"))

	staff := models.Staff{
		EmployeeNumber: r.FormValue("employee_number"),

		FirstName:  r.FormValue("first_name"),
		MiddleName: r.FormValue("middle_name"),
		LastName:   r.FormValue("last_name"),

		Gender: r.FormValue("gender"),

		DateOfBirth: r.FormValue("date_of_birth"),

		Nationality: r.FormValue("nationality"),

		State: r.FormValue("state"),
		LGA:   r.FormValue("lga"),

		Address: r.FormValue("address"),

		PhoneNumber: r.FormValue("phone_number"),

		Email: r.FormValue("email"),

		EducationLevel: r.FormValue("education_level"),

		DepartmentID: departmentID,

		EmploymentDate: r.FormValue("employment_date"),

		PhotoURL: imagePath,
	}

	if err := h.service.CreateStaff(staff); err != nil {

		log.Println("CREATE STAFF ERROR:", err)

		if strings.Contains(err.Error(), "employee_number") {
			http.Error(
				w,
				"Employee number already exists",
				http.StatusBadRequest,
			)
			return
		}

		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	http.Redirect(w, r, "/staff/list", http.StatusSeeOther)
}

// =======================
// UPDATE STAFF
// =======================
func (h *StaffHandler) UpdateStaff(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	departmentID, _ := strconv.Atoi(r.FormValue("department_id"))

	staff := models.Staff{
		ID: id,

		EmployeeNumber: r.FormValue("employee_number"),

		FirstName:  r.FormValue("first_name"),
		MiddleName: r.FormValue("middle_name"),
		LastName:   r.FormValue("last_name"),

		Gender: r.FormValue("gender"),

		DateOfBirth: r.FormValue("date_of_birth"),

		Nationality: r.FormValue("nationality"),

		State: r.FormValue("state"),
		LGA:   r.FormValue("lga"),

		Address: r.FormValue("address"),

		PhoneNumber: r.FormValue("phone_number"),

		Email: r.FormValue("email"),

		EducationLevel: r.FormValue("education_level"),

		DepartmentID: departmentID,

		EmploymentDate: r.FormValue("employment_date"),

		PhotoURL: r.FormValue("photo_url"),
	}

	if err := h.service.UpdateStaff(staff); err != nil {
		http.Error(w, "Update failed", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/staff/list", http.StatusSeeOther)
}

// =======================
// DELETE STAFF
// =======================
func (h *StaffHandler) DeleteStaff(w http.ResponseWriter, r *http.Request) {

	id := r.FormValue("id")

	if err := h.service.DeleteStaff(id); err != nil {
		http.Error(w, "Delete failed", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/staff/list", http.StatusSeeOther)
}

// =======================
// API: GET ALL STAFF (JSON)
// =======================
func (h *StaffHandler) GetAllStaff(w http.ResponseWriter, r *http.Request) {

	staffs, err := h.service.GetAllStaff()
	if err != nil {
		http.Error(w, "Failed to fetch staff", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(staffs)
}

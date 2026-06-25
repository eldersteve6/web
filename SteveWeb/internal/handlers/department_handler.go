package handlers

import (
	"ascii-org-platform/internal/models"
	"ascii-org-platform/internal/services"
	"html/template"
	"net/http"
)

type DepartmentHandler struct {
	service *services.DepartmentService
}

func NewDepartmentHandler(
	service *services.DepartmentService,
) *DepartmentHandler {

	return &DepartmentHandler{
		service: service,
	}
}

func (h *DepartmentHandler) DepartmentNewPage(
	w http.ResponseWriter,
	r *http.Request,
) {

	tmpl, err := template.ParseFiles(
		"web/templates/department_new.html",
	)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	tmpl.Execute(w, nil)
}

func (h *DepartmentHandler) CreateDepartment(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodPost {
		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	department := models.Department{
		Name: r.FormValue("name"),
	}

	err := h.service.CreateDepartment(department)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	http.Redirect(
		w,
		r,
		"/departments",
		http.StatusSeeOther,
	)
}

func (h *DepartmentHandler) DepartmentListPage(
	w http.ResponseWriter,
	r *http.Request,
) {

	departments, err := h.service.GetAllDepartments()
	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	tmpl, err := template.ParseFiles(
		"web/templates/department_list.html",
	)
	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	tmpl.Execute(w, departments)
}
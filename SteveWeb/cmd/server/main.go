package main

import (
	"log"
	"net/http"

	"ascii-org-platform/internal/auth"
	"ascii-org-platform/internal/db"
	"ascii-org-platform/internal/handlers"
	"ascii-org-platform/internal/repository"
	"ascii-org-platform/internal/services"
)

func main() {

	// =======================
	// DATABASE
	// =======================
	database := db.Connect()
	db.InitDB(database)

	// =======================
	// ROUTER
	// =======================
	mux := http.NewServeMux()

	// =======================
	// STATIC FILES
	// =======================
	fs := http.FileServer(http.Dir("web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// =======================
	// DEPARTMENT LAYER
	// =======================
	departmentRepo := repository.NewDepartmentRepository(database)

	departmentService := services.NewDepartmentService(
		departmentRepo,
	)

	departmentHandler := handlers.NewDepartmentHandler(
		departmentService,
	)

	// =======================
	// STAFF LAYER
	// =======================
	staffRepo := repository.NewStaffRepository(database)

	staffService := services.NewStaffService(
		staffRepo,
	)

	staffHandler := handlers.NewStaffHandler(
		staffService,
		departmentService,
	)

	// =======================
	// AUTH ROUTES
	// =======================
	mux.HandleFunc("/login", auth.LoginPage)
	mux.HandleFunc("/login-submit", auth.Login)

	// =======================
	// HOME PAGE
	// =======================
	mux.HandleFunc("/", handlers.HomePage)

	// =======================
	// STAFF PAGES
	// =======================
	mux.HandleFunc(
		"/staff/list",
		auth.RequireAuth(staffHandler.StaffListPage),
	)

	mux.HandleFunc(
		"/staff/new",
		auth.RequireAuth(staffHandler.StaffNewPage),
	)

	mux.HandleFunc(
		"/staff/edit",
		auth.RequireAuth(staffHandler.EditStaffPage),
	)

	// =======================
	// STAFF ACTIONS
	// =======================
	mux.HandleFunc(
		"/api/staff/create",
		auth.RequireAuth(staffHandler.CreateStaff),
	)

	mux.HandleFunc(
		"/staff/update",
		auth.RequireAuth(staffHandler.UpdateStaff),
	)

	mux.HandleFunc(
		"/staff/delete",
		auth.RequireAuth(staffHandler.DeleteStaff),
	)

	mux.HandleFunc(
		"/api/staff/all",
		auth.RequireAuth(staffHandler.GetAllStaff),
	)

	// =======================
	// DEPARTMENT PAGES
	// =======================
	mux.HandleFunc(
		"/departments",
		auth.RequireAuth(departmentHandler.DepartmentListPage),
	)

	mux.HandleFunc(
		"/departments/new",
		auth.RequireAuth(departmentHandler.DepartmentNewPage),
	)

	// =======================
	// DEPARTMENT ACTIONS
	// =======================
	mux.HandleFunc(
		"/departments/create",
		auth.RequireAuth(departmentHandler.CreateDepartment),
	)

	// =======================
	// HEALTH CHECK
	// =======================
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	// =======================
	// START SERVER
	// =======================
	log.Println("Server running on :8080")

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal("Server failed:", err)
	}
}
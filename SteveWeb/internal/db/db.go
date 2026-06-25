package db

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func Connect() *sql.DB {

	database, err := sql.Open("sqlite3", "./data.db")
	if err != nil {
		log.Fatal(err)
	}

	err = database.Ping()
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}

	log.Println("Database connected")

	return database
}

func InitDB(database *sql.DB) {

	staffTable := `
	CREATE TABLE IF NOT EXISTS staff (
		id INTEGER PRIMARY KEY AUTOINCREMENT,

		employee_number TEXT UNIQUE,

		first_name TEXT NOT NULL,
		middle_name TEXT,
		last_name TEXT NOT NULL,

		gender TEXT,

		date_of_birth TEXT,

		nationality TEXT,

		state TEXT,
		lga TEXT,

		address TEXT,

		phone_number TEXT,

		email TEXT,

		education_level TEXT,

		department_id INTEGER,

		job_title TEXT,

		employment_status TEXT,

		employment_date TEXT,

		photo_url TEXT,

		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err := database.Exec(staffTable)
	if err != nil {
		log.Fatal("Failed to create staff table:", err)
	}

	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE,
		password TEXT
	);`

	_, err = database.Exec(usersTable)
	if err != nil {
		log.Fatal("Failed to create users table:", err)
	}

	departmentTable := `
	CREATE TABLE IF NOT EXISTS departments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = database.Exec(departmentTable)
	if err != nil {
		log.Fatal("Failed to create departments table:", err)
	}

	log.Println("Tables ready")
}

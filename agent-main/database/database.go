package database

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func InitDatabase() *sql.DB {
	db, err := sql.Open("sqlite3", "./app.db")
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}

	createTableQuery := `CREATE TABLE IF NOT EXISTS doctors (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		specialty TEXT NOT NULL,
		calendar_id TEXT NOT NULL,
		duration INTEGER NOT NULL
	);`

	_, err = db.Exec(createTableQuery)
	if err != nil {
		log.Fatalf("Failed to create doctors table: %v", err)
	}

	// Check if the database is empty and insert initial data if needed
	row := db.QueryRow("SELECT COUNT(*) FROM doctors")
	var count int
	if err := row.Scan(&count); err != nil {
		log.Fatalf("Failed to check doctors table: %v", err)
	}

	if count == 0 {
		insertQuery := `INSERT INTO doctors (id, name, specialty, calendar_id, duration) VALUES (?, ?, ?, ?, ?)`
		_, err := db.Exec(insertQuery, 1, "Matheus", "cardiologista", "c_6074184f25646c4bb4ec27c5e5793e2161b2ba5b0791dbfc79b67565212a4073@group.calendar.google.com", 60)
		if err != nil {
			log.Fatalf("Failed to insert initial data into doctors table: %v", err)
		}
		_, err = db.Exec(insertQuery, 2, "Marta", "pediatria", "c_5493c5d2d21a513ed3efddc471f4a7507eb9597f4e05db5e3e3337503002f87e@group.calendar.google.com", 45)
		if err != nil {
			log.Fatalf("Failed to insert initial data into doctors table: %v", err)
		}
		_, err = db.Exec(insertQuery, 3, "Suellen", "nutricionista", "c_6dee61d6dec370f9013b4d7ac2d49c97282fd606f865a110b814b34535b6de1b@group.calendar.google.com", 30)
		if err != nil {
			log.Fatalf("Failed to insert initial data into doctors table: %v", err)
		}
	}

	return db
}

// Doctor struct represents a doctor record in the database
type Doctor struct {
	ID         int
	Name       string
	Specialty  string
	CalendarID string
}

func FindDoctorByName(db *sql.DB, name string) (*Doctor, error) {
	query := `SELECT id, name, specialty, calendar_id FROM doctors WHERE name = ?`
	row := db.QueryRow(query, name)

	doctor := &Doctor{}
	err := row.Scan(&doctor.ID, &doctor.Name, &doctor.Specialty, &doctor.CalendarID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No doctor found
		}
		return nil, err
	}

	return doctor, nil
}

func GetDoctorsBySpecialty(db *sql.DB, specialty string) ([]Doctor, error) {
	query := `SELECT id, name, specialty, calendar_id FROM doctors WHERE specialty = ?`
	rows, err := db.Query(query, specialty)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	doctors := []Doctor{}
	for rows.Next() {
		doctor := Doctor{}
		if err := rows.Scan(&doctor.ID, &doctor.Name, &doctor.Specialty, &doctor.CalendarID); err != nil {
			return nil, err
		}
		doctors = append(doctors, doctor)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return doctors, nil
}

func ListSpecialties(db *sql.DB) ([]string, error) {
	query := `SELECT DISTINCT specialty FROM doctors`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	specialties := []string{}
	for rows.Next() {
		var specialty string
		if err := rows.Scan(&specialty); err != nil {
			return nil, err
		}
		specialties = append(specialties, specialty)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return specialties, nil
}

package models

import "time"

type Doctor struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Specialty string    `json:"specialty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Patient struct {
	ID              int        `json:"id"`
	Name            string     `json:"name"`
	DateOfBirth     string     `json:"date_of_birth"`
	Address         string     `json:"address"`
	RegisteredAt    *time.Time `json:"registered_at,omitempty"`
	LastAssessment  *time.Time `json:"last_assessment,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type Assessment struct {
	ID          int       `json:"id"`
	PatientID   int       `json:"patient_id"`
	DoctorID    int       `json:"doctor_id"`
	Notes       string    `json:"notes"`
	CreatedAt   time.Time `json:"created_at"`
}


package storage

import (
	"time"

	"be-test-ordent/internal/models"
)

// Store is the interface for doctor/patient/assessment persistence.
// Implemented by MemoryStore and PostgresStore.
type Store interface {
	// Doctors
	ListDoctors() []*models.Doctor
	GetDoctor(id int) (*models.Doctor, error)
	CreateDoctor(d *models.Doctor) *models.Doctor
	UpdateDoctor(id int, update *models.Doctor) (*models.Doctor, error)
	DeleteDoctor(id int) error
	// Patients
	ListPatients() []*models.Patient
	GetPatient(id int) (*models.Patient, error)
	CreatePatient(p *models.Patient) *models.Patient
	UpdatePatient(id int, update *models.Patient) (*models.Patient, error)
	DeletePatient(id int) error
	RegisterPatient(id int, when time.Time) (*models.Patient, error)
	// Assessments
	CreateAssessment(a *models.Assessment) (*models.Assessment, error)
	ListAssessmentsByPatient(patientID int) []*models.Assessment
}

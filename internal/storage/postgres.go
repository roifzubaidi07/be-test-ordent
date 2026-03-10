package storage

import (
	"database/sql"
	"time"

	"be-test-ordent/internal/models"

	_ "github.com/lib/pq"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(dsn string) (*PostgresStore, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	s := &PostgresStore{db: db}
	if err := s.migrate(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *PostgresStore) migrate() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS doctors (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			specialty VARCHAR(255) NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS patients (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			date_of_birth VARCHAR(50) NOT NULL,
			address TEXT NOT NULL,
			registered_at TIMESTAMPTZ,
			last_assessment TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS assessments (
			id SERIAL PRIMARY KEY,
			patient_id INTEGER NOT NULL REFERENCES patients(id),
			doctor_id INTEGER NOT NULL REFERENCES doctors(id),
			notes TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
	}
	for _, q := range queries {
		if _, err := s.db.Exec(q); err != nil {
			return err
		}
	}
	return nil
}

func (s *PostgresStore) ListDoctors() []*models.Doctor {
	rows, err := s.db.Query(`SELECT id, name, specialty, created_at, updated_at FROM doctors ORDER BY id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []*models.Doctor
	for rows.Next() {
		var d models.Doctor
		if err := rows.Scan(&d.ID, &d.Name, &d.Specialty, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return out
		}
		out = append(out, &d)
	}
	return out
}

func (s *PostgresStore) GetDoctor(id int) (*models.Doctor, error) {
	var d models.Doctor
	err := s.db.QueryRow(`SELECT id, name, specialty, created_at, updated_at FROM doctors WHERE id = $1`, id).
		Scan(&d.ID, &d.Name, &d.Specialty, &d.CreatedAt, &d.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *PostgresStore) CreateDoctor(d *models.Doctor) *models.Doctor {
	now := time.Now()
	err := s.db.QueryRow(
		`INSERT INTO doctors (name, specialty, created_at, updated_at) VALUES ($1, $2, $3, $4) RETURNING id`,
		d.Name, d.Specialty, now, now,
	).Scan(&d.ID)
	if err != nil {
		return nil
	}
	d.CreatedAt = now
	d.UpdatedAt = now
	return d
}

func (s *PostgresStore) UpdateDoctor(id int, update *models.Doctor) (*models.Doctor, error) {
	now := time.Now()
	res, err := s.db.Exec(
		`UPDATE doctors SET name = $1, specialty = $2, updated_at = $3 WHERE id = $4`,
		update.Name, update.Specialty, now, id,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.GetDoctor(id)
}

func (s *PostgresStore) DeleteDoctor(id int) error {
	res, err := s.db.Exec(`DELETE FROM doctors WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) ListPatients() []*models.Patient {
	rows, err := s.db.Query(`SELECT id, name, date_of_birth, address, registered_at, last_assessment, created_at, updated_at FROM patients ORDER BY id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []*models.Patient
	for rows.Next() {
		var p models.Patient
		if err := rows.Scan(&p.ID, &p.Name, &p.DateOfBirth, &p.Address, &p.RegisteredAt, &p.LastAssessment, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return out
		}
		out = append(out, &p)
	}
	return out
}

func (s *PostgresStore) GetPatient(id int) (*models.Patient, error) {
	var p models.Patient
	err := s.db.QueryRow(
		`SELECT id, name, date_of_birth, address, registered_at, last_assessment, created_at, updated_at FROM patients WHERE id = $1`, id,
	).Scan(&p.ID, &p.Name, &p.DateOfBirth, &p.Address, &p.RegisteredAt, &p.LastAssessment, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *PostgresStore) CreatePatient(p *models.Patient) *models.Patient {
	now := time.Now()
	err := s.db.QueryRow(
		`INSERT INTO patients (name, date_of_birth, address, created_at, updated_at) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		p.Name, p.DateOfBirth, p.Address, now, now,
	).Scan(&p.ID)
	if err != nil {
		return nil
	}
	p.CreatedAt = now
	p.UpdatedAt = now
	return p
}

func (s *PostgresStore) UpdatePatient(id int, update *models.Patient) (*models.Patient, error) {
	now := time.Now()
	res, err := s.db.Exec(
		`UPDATE patients SET name = $1, date_of_birth = $2, address = $3, updated_at = $4 WHERE id = $5`,
		update.Name, update.DateOfBirth, update.Address, now, id,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.GetPatient(id)
}

func (s *PostgresStore) DeletePatient(id int) error {
	res, err := s.db.Exec(`DELETE FROM patients WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) RegisterPatient(id int, when time.Time) (*models.Patient, error) {
	res, err := s.db.Exec(`UPDATE patients SET registered_at = $1, updated_at = $2 WHERE id = $3`, when, when, id)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.GetPatient(id)
}

func (s *PostgresStore) CreateAssessment(a *models.Assessment) (*models.Assessment, error) {
	var exists int
	if err := s.db.QueryRow(`SELECT 1 FROM patients WHERE id = $1`, a.PatientID).Scan(&exists); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrPatientNotFound
		}
		return nil, err
	}
	if err := s.db.QueryRow(`SELECT 1 FROM doctors WHERE id = $1`, a.DoctorID).Scan(&exists); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrDoctorNotFound
		}
		return nil, err
	}
	now := time.Now()
	err := s.db.QueryRow(
		`INSERT INTO assessments (patient_id, doctor_id, notes, created_at) VALUES ($1, $2, $3, $4) RETURNING id`,
		a.PatientID, a.DoctorID, a.Notes, now,
	).Scan(&a.ID)
	if err != nil {
		return nil, err
	}
	a.CreatedAt = now
	_, _ = s.db.Exec(`UPDATE patients SET last_assessment = $1, updated_at = $2 WHERE id = $3`, now, now, a.PatientID)
	return a, nil
}

func (s *PostgresStore) ListAssessmentsByPatient(patientID int) []*models.Assessment {
	rows, err := s.db.Query(`SELECT id, patient_id, doctor_id, notes, created_at FROM assessments WHERE patient_id = $1 ORDER BY id`, patientID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []*models.Assessment
	for rows.Next() {
		var a models.Assessment
		if err := rows.Scan(&a.ID, &a.PatientID, &a.DoctorID, &a.Notes, &a.CreatedAt); err != nil {
			return out
		}
		out = append(out, &a)
	}
	return out
}

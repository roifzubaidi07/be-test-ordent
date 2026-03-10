package storage

import (
	"errors"
	"sync"
	"time"

	"be-test-ordent/internal/models"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrPatientNotFound = errors.New("patient not found")
	ErrDoctorNotFound  = errors.New("doctor not found")
)

type MemoryStore struct {
	mu               sync.RWMutex
	doctors          map[int]*models.Doctor
	patients         map[int]*models.Patient
	assessments      map[int]*models.Assessment
	nextDoctorID     int
	nextPatientID    int
	nextAssessmentID int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		doctors:          make(map[int]*models.Doctor),
		patients:         make(map[int]*models.Patient),
		assessments:      make(map[int]*models.Assessment),
		nextDoctorID:     1,
		nextPatientID:    1,
		nextAssessmentID: 1,
	}
}

// Doctor operations

func (s *MemoryStore) ListDoctors() []*models.Doctor {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*models.Doctor, 0, len(s.doctors))
	for _, d := range s.doctors {
		out = append(out, d)
	}
	return out
}

func (s *MemoryStore) GetDoctor(id int) (*models.Doctor, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.doctors[id]
	if !ok {
		return nil, ErrNotFound
	}
	return d, nil
}

func (s *MemoryStore) CreateDoctor(d *models.Doctor) *models.Doctor {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	d.ID = s.nextDoctorID
	s.nextDoctorID++
	d.CreatedAt = now
	d.UpdatedAt = now
	s.doctors[d.ID] = d
	return d
}

func (s *MemoryStore) UpdateDoctor(id int, update *models.Doctor) (*models.Doctor, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.doctors[id]
	if !ok {
		return nil, ErrNotFound
	}
	existing.Name = update.Name
	existing.Specialty = update.Specialty
	existing.UpdatedAt = time.Now()
	return existing, nil
}

func (s *MemoryStore) DeleteDoctor(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.doctors[id]; !ok {
		return ErrNotFound
	}
	delete(s.doctors, id)
	return nil
}

// Patient operations

func (s *MemoryStore) ListPatients() []*models.Patient {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*models.Patient, 0, len(s.patients))
	for _, p := range s.patients {
		out = append(out, p)
	}
	return out
}

func (s *MemoryStore) GetPatient(id int) (*models.Patient, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.patients[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) CreatePatient(p *models.Patient) *models.Patient {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	p.ID = s.nextPatientID
	s.nextPatientID++
	p.CreatedAt = now
	p.UpdatedAt = now
	s.patients[p.ID] = p
	return p
}

func (s *MemoryStore) UpdatePatient(id int, update *models.Patient) (*models.Patient, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.patients[id]
	if !ok {
		return nil, ErrNotFound
	}
	existing.Name = update.Name
	existing.DateOfBirth = update.DateOfBirth
	existing.Address = update.Address
	existing.UpdatedAt = time.Now()
	return existing, nil
}

func (s *MemoryStore) DeletePatient(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.patients[id]; !ok {
		return ErrNotFound
	}
	delete(s.patients, id)
	return nil
}

func (s *MemoryStore) RegisterPatient(id int, when time.Time) (*models.Patient, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.patients[id]
	if !ok {
		return nil, ErrNotFound
	}
	p.RegisteredAt = &when
	p.UpdatedAt = when
	return p, nil
}

// Assessment operations

func (s *MemoryStore) CreateAssessment(a *models.Assessment) (*models.Assessment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.patients[a.PatientID]; !ok {
		return nil, ErrPatientNotFound
	}
	if _, ok := s.doctors[a.DoctorID]; !ok {
		return nil, ErrDoctorNotFound
	}
	now := time.Now()
	a.ID = s.nextAssessmentID
	s.nextAssessmentID++
	a.CreatedAt = now
	s.assessments[a.ID] = a

	if p, ok := s.patients[a.PatientID]; ok {
		p.LastAssessment = &now
		p.UpdatedAt = now
	}
	return a, nil
}

func (s *MemoryStore) ListAssessmentsByPatient(patientID int) []*models.Assessment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []*models.Assessment{}
	for _, a := range s.assessments {
		if a.PatientID == patientID {
			out = append(out, a)
		}
	}
	return out
}

package server

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"be-test-ordent/internal/auth"
	"be-test-ordent/internal/config"
	"be-test-ordent/internal/models"
	"be-test-ordent/internal/storage"

	"github.com/gin-gonic/gin"
)

type Server struct {
	cfg   *config.Config
	store storage.Store
}

func New(cfg *config.Config, store storage.Store) *Server {
	return &Server{
		cfg:   cfg,
		store: store,
	}
}

func (s *Server) Router() *gin.Engine {
	r := gin.Default()

	r.POST("/login", auth.LoginHandler(s.cfg))

	api := r.Group("/api")
	{
		// Doctors (admin protected)
		doctors := api.Group("/doctors", auth.JWTMiddleware(s.cfg, "admin"))
		doctors.GET("", s.listDoctors)
		doctors.POST("", s.createDoctor)
		doctors.GET("/:id", s.getDoctor)
		doctors.PUT("/:id", s.updateDoctor)
		doctors.DELETE("/:id", s.deleteDoctor)

		// Patients (admin for CRUD, doctor/admin for assessments)
		patients := api.Group("/patients")

		patients.GET("", auth.JWTMiddleware(s.cfg, "admin"), s.listPatients)
		patients.POST("", auth.JWTMiddleware(s.cfg, "admin"), s.createPatient)
		patients.GET("/:id", auth.JWTMiddleware(s.cfg, "admin"), s.getPatient)
		patients.PUT("/:id", auth.JWTMiddleware(s.cfg, "admin"), s.updatePatient)
		patients.DELETE("/:id", auth.JWTMiddleware(s.cfg, "admin"), s.deletePatient)

		patients.POST("/:id/register", auth.JWTMiddleware(s.cfg, "admin"), s.registerPatient)

		patients.POST("/:id/assessments", auth.JWTMiddleware(s.cfg, "doctor", "admin"), s.createAssessment)
		patients.GET("/:id/assessments", auth.JWTMiddleware(s.cfg, "doctor", "admin"), s.listAssessmentsByPatient)
	}

	// simple health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return r
}

// Handlers for Doctors

func (s *Server) listDoctors(c *gin.Context) {
	c.JSON(http.StatusOK, s.store.ListDoctors())
}

func (s *Server) getDoctor(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	d, err := s.store.GetDoctor(id)
	if err != nil {
		status := http.StatusInternalServerError
		if err == storage.ErrNotFound {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, d)
}

func (s *Server) createDoctor(c *gin.Context) {
	var req struct {
		Name      string `json:"name" binding:"required"`
		Specialty string `json:"specialty" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	d := &models.Doctor{
		Name:      req.Name,
		Specialty: req.Specialty,
	}
	created := s.store.CreateDoctor(d)
	c.JSON(http.StatusCreated, created)
}

func (s *Server) updateDoctor(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		Name      string `json:"name" binding:"required"`
		Specialty string `json:"specialty" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	update := &models.Doctor{
		Name:      req.Name,
		Specialty: req.Specialty,
	}
	d, err := s.store.UpdateDoctor(id, update)
	if err != nil {
		status := http.StatusInternalServerError
		if err == storage.ErrNotFound {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, d)
}

func (s *Server) deleteDoctor(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := s.store.DeleteDoctor(id); err != nil {
		status := http.StatusInternalServerError
		if err == storage.ErrNotFound {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// Handlers for Patients

func (s *Server) listPatients(c *gin.Context) {
	c.JSON(http.StatusOK, s.store.ListPatients())
}

func (s *Server) getPatient(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	p, err := s.store.GetPatient(id)
	if err != nil {
		status := http.StatusInternalServerError
		if err == storage.ErrNotFound {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, p)
}

func (s *Server) createPatient(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		DateOfBirth string `json:"date_of_birth" binding:"required"`
		Address     string `json:"address" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	p := &models.Patient{
		Name:        req.Name,
		DateOfBirth: req.DateOfBirth,
		Address:     req.Address,
	}
	created := s.store.CreatePatient(p)
	c.JSON(http.StatusCreated, created)
}

func (s *Server) updatePatient(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		Name        string `json:"name" binding:"required"`
		DateOfBirth string `json:"date_of_birth" binding:"required"`
		Address     string `json:"address" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	update := &models.Patient{
		Name:        req.Name,
		DateOfBirth: req.DateOfBirth,
		Address:     req.Address,
	}
	p, err := s.store.UpdatePatient(id, update)
	if err != nil {
		status := http.StatusInternalServerError
		if err == storage.ErrNotFound {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, p)
}

func (s *Server) deletePatient(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := s.store.DeletePatient(id); err != nil {
		status := http.StatusInternalServerError
		if err == storage.ErrNotFound {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) registerPatient(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	now := time.Now()
	p, err := s.store.RegisterPatient(id, now)
	if err != nil {
		status := http.StatusInternalServerError
		if err == storage.ErrNotFound {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, p)
}

// Handlers for Assessment

func (s *Server) createAssessment(c *gin.Context) {
	patientID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid patient id"})
		return
	}
	var req struct {
		DoctorID int    `json:"doctor_id" binding:"required"`
		Notes    string `json:"notes" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	a := &models.Assessment{
		PatientID: patientID,
		DoctorID:  req.DoctorID,
		Notes:     req.Notes,
	}
	created, err := s.store.CreateAssessment(a)
	if err != nil {
		status := http.StatusInternalServerError
		if err == storage.ErrNotFound || err == storage.ErrPatientNotFound || err == storage.ErrDoctorNotFound {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (s *Server) listAssessmentsByPatient(c *gin.Context) {
	patientID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid patient id"})
		return
	}
	assessments := s.store.ListAssessmentsByPatient(patientID)
	c.JSON(http.StatusOK, assessments)
}

// Helper function to build address string

func (s *Server) Addr() string {
	return fmt.Sprintf(":%d", s.cfg.Server.Port)
}


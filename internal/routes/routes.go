package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kumartushar0605/caresync-go-backend/internal/handlers"
	"github.com/kumartushar0605/caresync-go-backend/internal/services"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.Engine, db *mongo.Database, gemini *services.GeminiService) {
	hospitalHandler := handlers.NewHospitalHandler(db)
	deptHandler := handlers.NewDepartmentHandler(db)
	doctorHandler := handlers.NewDoctorHandler(db)
	aiHandler := handlers.NewAIHandler(gemini, db)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "caresync-go-backend"})
		})

		// Hospitals, Beds & Facilities
		v1.POST("/hospitals", hospitalHandler.CreateHospital)
		v1.GET("/hospitals", hospitalHandler.ListHospitals)
		v1.GET("/hospitals/:id", hospitalHandler.GetHospital)
		v1.PATCH("/hospitals/:id/beds", hospitalHandler.UpdateBeds)
		v1.PATCH("/hospitals/:id/facilities", hospitalHandler.UpdateFacilities)

		// Departments
		v1.POST("/departments", deptHandler.CreateDepartment)
		v1.GET("/departments", deptHandler.ListDepartments)

		// Doctors
		v1.POST("/doctors", doctorHandler.CreateDoctor)
		v1.GET("/doctors", doctorHandler.ListDoctors)
		v1.PATCH("/doctors/:id/availability", doctorHandler.UpdateAvailability)

		// Gemini AI Symptom Analysis & Hospital Recommendation
		v1.POST("/ai/analyze-symptoms", aiHandler.AnalyzeSymptomsAndRecommend)
	}
}

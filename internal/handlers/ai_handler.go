package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kumartushar0605/caresync-go-backend/internal/models"
	"github.com/kumartushar0605/caresync-go-backend/internal/services"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AIHandler struct {
	Gemini      *services.GeminiService
	HospitalCol *mongo.Collection
}

func NewAIHandler(gemini *services.GeminiService, db *mongo.Database) *AIHandler {
	return &AIHandler{
		Gemini:      gemini,
		HospitalCol: db.Collection("hospitals"),
	}
}

func (h *AIHandler) AnalyzeSymptomsAndRecommend(c *gin.Context) {
	var req models.SymptomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	analysis, err := h.Gemini.AnalyzeSymptoms(ctx, req.Symptoms)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI analysis failed: " + err.Error()})
		return
	}

	// Find hospitals matching recommended department and available beds
	filter := bson.M{
		"specialties":                    bson.M{"$regex": analysis.RecommendedDepartment, "$options": "i"},
		"bed_availability.available_beds": bson.M{"$gt": 0},
	}
	if req.City != "" {
		filter["city"] = bson.M{"$regex": req.City, "$options": "i"}
	}
	if req.Latitude != 0 && req.Longitude != 0 {
		filter["location"] = bson.M{
			"$near": bson.M{
				"$geometry": bson.M{
					"type":        "Point",
					"coordinates": []float64{req.Longitude, req.Latitude},
				},
				"$maxDistance": 25000, // 25 km
			},
		}
	}

	cursor, err := h.HospitalCol.Find(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query matching hospitals"})
		return
	}
	defer cursor.Close(ctx)

	var hospitals []models.Hospital
	if err := cursor.All(ctx, &hospitals); err != nil {
		hospitals = []models.Hospital{}
	}
	if hospitals == nil {
		hospitals = []models.Hospital{}
	}

	c.JSON(http.StatusOK, models.SymptomAnalysisResponse{
		Analysis:             *analysis,
		RecommendedHospitals: hospitals,
	})
}

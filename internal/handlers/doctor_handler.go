package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kumartushar0605/caresync-go-backend/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type DoctorHandler struct {
	Col *mongo.Collection
}

func NewDoctorHandler(db *mongo.Database) *DoctorHandler {
	return &DoctorHandler{Col: db.Collection("doctors")}
}

func (h *DoctorHandler) CreateDoctor(c *gin.Context) {
	var doc models.Doctor
	if err := c.ShouldBindJSON(&doc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	doc.UpdatedAt = time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := h.Col.InsertOne(ctx, doc)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create doctor"})
		return
	}
	doc.ID = res.InsertedID.(primitive.ObjectID)
	c.JSON(http.StatusCreated, doc)
}

func (h *DoctorHandler) ListDoctors(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{}
	if hospIDStr := c.Query("hospital_id"); hospIDStr != "" {
		if hospID, err := primitive.ObjectIDFromHex(hospIDStr); err == nil {
			filter["hospital_id"] = hospID
		}
	}
	if dept := c.Query("department"); dept != "" {
		filter["department_name"] = bson.M{"$regex": dept, "$options": "i"}
	}

	cursor, err := h.Col.Find(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch doctors"})
		return
	}
	defer cursor.Close(ctx)

	var doctors []models.Doctor
	if err := cursor.All(ctx, &doctors); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decode doctors"})
		return
	}
	if doctors == nil {
		doctors = []models.Doctor{}
	}
	c.JSON(http.StatusOK, doctors)
}

func (h *DoctorHandler) UpdateAvailability(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid doctor id"})
		return
	}

	var body struct {
		Available bool   `json:"available"`
		Schedule  string `json:"schedule"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	setFields := bson.M{
		"available":  body.Available,
		"updated_at": time.Now(),
	}
	if body.Schedule != "" {
		setFields["schedule"] = body.Schedule
	}

	res, err := h.Col.UpdateByID(ctx, id, bson.M{"$set": setFields})
	if err != nil || res.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "doctor not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "doctor availability updated"})
}

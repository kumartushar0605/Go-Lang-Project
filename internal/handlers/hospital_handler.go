package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kumartushar0605/caresync-go-backend/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type HospitalHandler struct {
	Col *mongo.Collection
}

func NewHospitalHandler(db *mongo.Database) *HospitalHandler {
	return &HospitalHandler{Col: db.Collection("hospitals")}
}

func (h *HospitalHandler) CreateHospital(c *gin.Context) {
	var hospital models.Hospital
	if err := c.ShouldBindJSON(&hospital); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if hospital.Location.Type == "" {
		hospital.Location.Type = "Point"
	}
	if len(hospital.Location.Coordinates) != 2 {
		hospital.Location.Coordinates = []float64{85.8245, 20.2961} // Default: Bhubaneswar
	}
	hospital.UpdatedAt = time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := h.Col.InsertOne(ctx, hospital)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create hospital"})
		return
	}

	hospital.ID = res.InsertedID.(primitive.ObjectID)
	c.JSON(http.StatusCreated, hospital)
}

func (h *HospitalHandler) ListHospitals(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{}
	if city := c.Query("city"); city != "" {
		filter["city"] = bson.M{"$regex": city, "$options": "i"}
	}
	if specialty := c.Query("specialty"); specialty != "" {
		filter["specialties"] = bson.M{"$regex": specialty, "$options": "i"}
	}

	// Optional geospatial query: ?lat=20.29&lng=85.82&radius_km=10
	if latStr, lngStr := c.Query("lat"), c.Query("lng"); latStr != "" && lngStr != "" {
		lat, err1 := strconv.ParseFloat(latStr, 64)
		lng, err2 := strconv.ParseFloat(lngStr, 64)
		radiusKm := 15.0
		if rStr := c.Query("radius_km"); rStr != "" {
			if r, err := strconv.ParseFloat(rStr, 64); err == nil {
				radiusKm = r
			}
		}
		if err1 == nil && err2 == nil {
			filter["location"] = bson.M{
				"$near": bson.M{
					"$geometry": bson.M{
						"type":        "Point",
						"coordinates": []float64{lng, lat},
					},
					"$maxDistance": radiusKm * 1000,
				},
			}
		}
	}

	cursor, err := h.Col.Find(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch hospitals"})
		return
	}
	defer cursor.Close(ctx)

	var hospitals []models.Hospital
	if err := cursor.All(ctx, &hospitals); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decode hospitals"})
		return
	}
	if hospitals == nil {
		hospitals = []models.Hospital{}
	}

	c.JSON(http.StatusOK, hospitals)
}

func (h *HospitalHandler) GetHospital(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid hospital id"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var hospital models.Hospital
	if err := h.Col.FindOne(ctx, bson.M{"_id": id}).Decode(&hospital); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "hospital not found"})
		return
	}

	c.JSON(http.StatusOK, hospital)
}

func (h *HospitalHandler) UpdateBeds(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid hospital id"})
		return
	}

	var beds models.BedAvailability
	if err := c.ShouldBindJSON(&beds); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := bson.M{
		"$set": bson.M{
			"bed_availability": beds,
			"updated_at":       time.Now(),
		},
	}

	res, err := h.Col.UpdateByID(ctx, id, update)
	if err != nil || res.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "hospital not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "bed availability updated", "bed_availability": beds})
}

func (h *HospitalHandler) UpdateFacilities(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid hospital id"})
		return
	}

	var status models.FacilityStatus
	if err := c.ShouldBindJSON(&status); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := bson.M{
		"$set": bson.M{
			"facility_status": status,
			"updated_at":      time.Now(),
		},
	}

	res, err := h.Col.UpdateByID(ctx, id, update)
	if err != nil || res.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "hospital not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "facility status updated", "facility_status": status})
}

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

type DepartmentHandler struct {
	Col *mongo.Collection
}

func NewDepartmentHandler(db *mongo.Database) *DepartmentHandler {
	return &DepartmentHandler{Col: db.Collection("departments")}
}

func (h *DepartmentHandler) CreateDepartment(c *gin.Context) {
	var dept models.Department
	if err := c.ShouldBindJSON(&dept); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	dept.UpdatedAt = time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := h.Col.InsertOne(ctx, dept)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create department"})
		return
	}
	dept.ID = res.InsertedID.(primitive.ObjectID)
	c.JSON(http.StatusCreated, dept)
}

func (h *DepartmentHandler) ListDepartments(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{}
	if hospIDStr := c.Query("hospital_id"); hospIDStr != "" {
		if hospID, err := primitive.ObjectIDFromHex(hospIDStr); err == nil {
			filter["hospital_id"] = hospID
		}
	}

	cursor, err := h.Col.Find(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch departments"})
		return
	}
	defer cursor.Close(ctx)

	var departments []models.Department
	if err := cursor.All(ctx, &departments); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decode departments"})
		return
	}
	if departments == nil {
		departments = []models.Department{}
	}
	c.JSON(http.StatusOK, departments)
}

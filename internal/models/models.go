package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GeoJSONPoint struct {
	Type        string    `bson:"type" json:"type"`               // "Point"
	Coordinates []float64 `bson:"coordinates" json:"coordinates"` // [longitude, latitude]
}

type BedAvailability struct {
	TotalBeds       int `bson:"total_beds" json:"total_beds"`
	AvailableBeds   int `bson:"available_beds" json:"available_beds"`
	ICUBedsTotal    int `bson:"icu_beds_total" json:"icu_beds_total"`
	ICUBedsAvail    int `bson:"icu_beds_available" json:"icu_beds_available"`
	EmergencyBeds   int `bson:"emergency_beds" json:"emergency_beds"`
	VentilatorsFree int `bson:"ventilators_free" json:"ventilators_free"`
}

type FacilityStatus struct {
	EmergencyOpen bool   `bson:"emergency_open" json:"emergency_open"`
	OxygenSupply  string `bson:"oxygen_supply" json:"oxygen_supply"` // "Normal", "Low", "Critical"
	BloodBank     bool   `bson:"blood_bank" json:"blood_bank"`
	Pharmacy24x7  bool   `bson:"pharmacy_24x7" json:"pharmacy_24x7"`
	AmbulanceCount int   `bson:"ambulance_count" json:"ambulance_count"`
}

type Hospital struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name            string             `bson:"name" json:"name" binding:"required"`
	Address         string             `bson:"address" json:"address" binding:"required"`
	City            string             `bson:"city" json:"city" binding:"required"`
	Phone           string             `bson:"phone" json:"phone"`
	Specialties     []string           `bson:"specialties" json:"specialties"`
	Location        GeoJSONPoint       `bson:"location" json:"location"`
	BedAvailability BedAvailability    `bson:"bed_availability" json:"bed_availability"`
	FacilityStatus  FacilityStatus     `bson:"facility_status" json:"facility_status"`
	UpdatedAt       time.Time          `bson:"updated_at" json:"updated_at"`
}

type Department struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	HospitalID  primitive.ObjectID `bson:"hospital_id" json:"hospital_id" binding:"required"`
	Name        string             `bson:"name" json:"name" binding:"required"`
	Description string             `bson:"description" json:"description"`
	HeadDoctor  string             `bson:"head_doctor" json:"head_doctor"`
	IsActive    bool               `bson:"is_active" json:"is_active"`
	UpdatedAt   time.Time          `bson:"updated_at" json:"updated_at"`
}

type Doctor struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	HospitalID     primitive.ObjectID `bson:"hospital_id" json:"hospital_id" binding:"required"`
	DepartmentName string             `bson:"department_name" json:"department_name" binding:"required"`
	Name           string             `bson:"name" json:"name" binding:"required"`
	Specialization string             `bson:"specialization" json:"specialization"`
	ExperienceYrs  int                `bson:"experience_years" json:"experience_years"`
	Available      bool               `bson:"available" json:"available"`
	Schedule       string             `bson:"schedule" json:"schedule"` // e.g., "Mon-Fri 09:00-17:00"
	UpdatedAt      time.Time          `bson:"updated_at" json:"updated_at"`
}

type SymptomRequest struct {
	Symptoms  string  `json:"symptoms" binding:"required"`
	City      string  `json:"city"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type AIRecommendation struct {
	RecommendedDepartment string   `json:"recommended_department"`
	UrgencyLevel          string   `json:"urgency_level"` // Low, Moderate, High, Emergency
	Reasoning             string   `json:"reasoning"`
	FirstAidTips          []string `json:"first_aid_tips"`
}

type SymptomAnalysisResponse struct {
	Analysis             AIRecommendation `json:"analysis"`
	RecommendedHospitals []Hospital       `json:"recommended_hospitals"`
}

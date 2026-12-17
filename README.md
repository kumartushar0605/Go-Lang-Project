# CareSync: Hospital Management Backend (Go)

A containerized **Go (Golang)** REST API backend for **CareSync**, an AI-powered hospital finder and management system built with **Gin**, **MongoDB**, **Docker**, and **Gemini AI**.

## Features
- **AI Symptom Analysis & Hospital Recommendations**: Uses Gemini AI to map patient symptoms to the right medical department and urgency level, then queries MongoDB for nearby hospitals with available beds.
- **Hospital, Bed & Facility Management**: Real-time REST APIs for managing hospital profiles, bed/ICU/ventilator availability, and facility status (oxygen, blood bank, emergency, ambulances).
- **Doctors & Departments**: CRUD and availability scheduling APIs per hospital and department.
- **Geospatial Search**: MongoDB `2dsphere` index for finding nearby hospitals by latitude, longitude, and radius.
- **Dockerized**: Multi-stage `Dockerfile` and `docker-compose.yml` with MongoDB health checks.

## Quick Start (Docker)
1. Copy `.env.example` to `.env` and add your `GEMINI_API_KEY` (optional: falls back to built-in triage logic if omitted).
2. Run:
   ```bash
   docker compose up --build
   ```
3. Verify health:
   ```bash
   curl http://localhost:8080/api/v1/health
   ```

## Local Development (Without Docker)
Ensure MongoDB is running on `localhost:27017`, then:
```bash
go mod tidy
go run ./cmd/server
```

## API Endpoints
| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/api/v1/health` | Service health check |
| `POST` | `/api/v1/hospitals` | Register a new hospital |
| `GET` | `/api/v1/hospitals?city=&specialty=&lat=&lng=&radius_km=` | Search/filter hospitals |
| `GET` | `/api/v1/hospitals/:id` | Get hospital details |
| `PATCH` | `/api/v1/hospitals/:id/beds` | Update real-time bed & ICU availability |
| `PATCH` | `/api/v1/hospitals/:id/facilities` | Update facility status (oxygen, ER, blood bank) |
| `POST` | `/api/v1/departments` | Add a department |
| `GET` | `/api/v1/departments?hospital_id=` | List departments |
| `POST` | `/api/v1/doctors` | Add a doctor |
| `GET` | `/api/v1/doctors?hospital_id=&department=` | List doctors |
| `PATCH` | `/api/v1/doctors/:id/availability` | Update doctor availability/schedule |
| `POST` | `/api/v1/ai/analyze-symptoms` | Analyze symptoms with Gemini AI & recommend hospitals |

## Sample Request: AI Symptom Analysis
```bash
curl -X POST http://localhost:8080/api/v1/ai/analyze-symptoms \
  -H "Content-Type: application/json" \
  -d '{
    "symptoms": "severe chest pain and shortness of breath",
    "city": "Bhubaneswar"
  }'
```

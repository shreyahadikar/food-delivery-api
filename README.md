# Food Delivery REST API

## Project Overview

This project is a REST API for managing food delivery orders similar to Uber Eats or DoorDash.

The system coordinates three user roles:

- Customer
- Restaurant
- Driver

The core focus of this project is implementing a robust state machine that enforces valid order lifecycle transitions and prevents invalid updates.

---

## Tech Stack

- Language: Go (Golang)
- Router: Gorilla Mux
- Database: PostgreSQL
- Architecture: Layered (Handler → Service → Repository)

---

## Project Structure

```
food-delivery-api/
│
├── cmd/server/main.go
├── internal/
│   ├── handlers/
│   ├── service/
│   ├── repository/
│   ├── models/
│   ├── state/
│   └── database/
│
├── migrations/schema.sql
├── README.md
├── STATE_MACHINE.md
├── APPROACH_EXPLANATION.md
└── state_machine.svg
```

---

## Order Lifecycle

The order follows a strict lifecycle:

PLACED → ACCEPTED → PREPARING → READY_FOR_PICKUP → PICKED_UP → DELIVERED

Alternative transitions:

- PLACED → REJECTED
- PLACED → CANCELLED

Terminal states:
- REJECTED
- DELIVERED
- CANCELLED

For a visual diagram, see:

[State Machine Diagram](state_diagram.svg)

---

## Role Permissions

### Customer
- Cancel order (only in valid states)

### Restaurant
- Accept order
- Reject order
- Mark as Preparing
- Mark as Ready for Pickup

### Driver
- Mark as Picked Up
- Mark as Delivered

Unauthorized actions are rejected.

---

## API Endpoints

### Create Order

POST /orders

Request body:

```json
{
  "customer_id": "uuid",
  "restaurant_id": "uuid"
}
```

---

### Update Order Status

PUT /orders/{id}/status

Request body:

```json
{
  "status": "ACCEPTED",
  "role": "restaurant"
}
```

---

### Get Order History

GET /orders/{id}/history

---

## Database Schema

### orders table

- id (UUID)
- customer_id (UUID)
- restaurant_id (UUID)
- driver_id (UUID)
- status (TEXT)
- created_at (TIMESTAMP)

### order_status_history table

- id (UUID)
- order_id (UUID)
- from_status (TEXT)
- to_status (TEXT)
- changed_at (TIMESTAMP)

---

## How to Run

1. Install dependencies:

```
go mod tidy
```

2. Create database:

```
CREATE DATABASE food_delivery;
```

3. Run migrations:

```
psql -U postgres -d food_delivery -f migrations/schema.sql
```

4. Start server:

```
go run cmd/server/main.go
```

Server runs on:

```
http://localhost:8080
```

---

## Key Design Concept

The system prevents invalid state transitions using:

- Centralized state machine
- Role-based validation
- Two-layer validation (role + state)
- Persistent transition history

This guarantees data integrity and predictable lifecycle management.
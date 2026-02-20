                                                          Food Delivery REST API
i.PROJECT OVERVIEW
This project is a REST API for managing food delivery orders, similar to platforms such as Uber Eats or DoorDash. The system coordinates three types of users: customers, restaurants, and drivers.

The core challenge of this implementation is enforcing a robust order lifecycle using a state machine. The system ensures that:

                ->Orders move only through valid state transitions

                ->Unauthorized roles cannot perform restricted actions

                ->All status changes are tracked and stored persistently

                ->Invalid transitions are rejected

The application is built using Go and PostgreSQL, following a clean layered architecture.


ii.FEATURES
1.Create food delivery orders
2.Manage order lifecycle transitions
3.Enforce valid state transitions using a state machine
4.Role-based access control
5.Persistent storage using PostgreSQL
6.Order status history tracking (audit trail)
7.Layered architecture (Handler → Service → Repository)


iii.TECHNOLOGY STACK
->Language: Go (Golang)
->Router: Gorilla Mux
->Database: PostgreSQL
->PostgreSQL Driver: lib/pq
->Architecture: Layered architecture with separation of concerns


iv.PROJECT STRUCTURE:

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
├── migrations/schema.sql
├── README.md
├── STATE_MACHINE.md
└── APPROACH_EXPLANATION.md

v.ORDER LIFECYCLE
The system enforces the following order lifecycle:
PLACED
  ↓
ACCEPTED or REJECTED
  ↓
PREPARING
  ↓
READY_FOR_PICKUP
  ↓
PICKED_UP
  ↓
DELIVERED

Invalid transitions are rejected by the state machine.


vi.ROLE PERMISSIONS

Each user role is restricted to specific actions:

Customer:
1.Cancel order

Restaurant:
1.Accept order
2.Reject order
3.Mark as Preparing
4.Mark as Ready for Pickup

Driver:
1.Mark as Picked Up
2.Mark as Delivered

If a role attempts an unauthorized action, the request is rejected.


vii.API ENDPOINTS

1.Create Order
POST /orders
Request:
{
  "customer_id": "uuid",
  "restaurant_id": "uuid"
}
Response:
{
  "id": "uuid",
  "status": "PLACED"
}

2.Update Order Status
PUT /orders/{id}/status
Request:
{
  "status": "ACCEPTED",
  "role": "restaurant"
}
Response:
The request will fail if:
i.The role is not allowed to perform the action
ii.The state transition is invalid


3.Get Order Status History
GET /orders/{id}/history
Response:
[
  {
    "order_id": "uuid",
    "from_status": "PLACED",
    "to_status": "ACCEPTED"
  }
]


viii.DATABASE SCHEMA

a.orders Table
id (UUID, Primary Key)
customer_id (UUID)
restaurant_id (UUID)
driver_id (UUID)
status (TEXT)
created_at (TIMESTAMP)

b.order_status_history Table
id (UUID, Primary Key)
order_id (UUID)
from_status (TEXT)
to_status (TEXT)
changed_at (TIMESTAMP)

The order_status_history table ensures that every state change is recorded for auditing purposes.

ix.STATE MACHINE ENFORCEMENT
The system uses a state machine to ensure valid transitions between order states.
Two validation layers are applied:
1.Role-based permission validation
2.State transition validation

An update request succeeds only if both validations pass. If either fails, the request is rejected.

This guarantees:
->No skipping of states
->No unauthorized state changes
->Consistent and predictable order lifecycle management

HOW TO RUN?
1.Install Dependencies
   go mod tidy
2.Set Up PostgreSQL
Create the database:   
CREATE DATABASE food_delivery;

Apply the schema:
psql -U postgres -d food_delivery -f migrations/schema.sql

3.Configure Database Connection

Open: internal/database/postgres.go
Update the connection string with your PostgreSQL password:
password=YOUR_PASSWORD

4.Run the Server
 go run cmd/server/main.go
If successful, you will see:
Connected to PostgreSQL!
Server running on port 8080...

5.Testing
You can test the API using:
Thunder Client (VS Code)/Postman/curl
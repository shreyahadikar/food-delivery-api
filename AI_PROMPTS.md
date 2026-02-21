# AI Prompts Used During Development

## AI Usage Disclosure

AI tools were used during the development of this project mainly for guidance, structure suggestions, and faster iteration. The core implementation, integration, testing, and validation were done manually.

I did not rely on AI to automatically generate the final system. Instead, I used it as a reference tool while designing and implementing the architecture.

Below are representative prompts used during development.

---

## 1. Initial API Design

**Prompt:**

Build a REST API in Go for a food delivery system with customers, restaurants, and drivers. Implement order lifecycle state transitions and prevent invalid state changes using a state machine.

---

## 2. State Machine Implementation

**Prompt:**

How to implement a state machine in Go to manage order statuses like PLACED → ACCEPTED → PREPARING → READY_FOR_PICKUP → PICKED_UP → DELIVERED, while preventing invalid transitions?

---

## 3. Role-Based Authorization Logic

**Prompt:**

Implement role-based validation in Go where:
- Customers can cancel orders
- Restaurants can accept, reject, and prepare orders
- Drivers can pick up and deliver orders

---

## 4. Database Schema Design

**Prompt:**

Design PostgreSQL tables for orders and order_status_history using UUID primary keys and proper foreign key relationships.

---

## 5. Service Layer Validation

**Prompt:**

How to structure a service layer in Go that validates state transitions, role permissions, updates order status, and records transition history?

---


## Notes

- Minor debugging prompts related to syntax or compilation errors were used during development.
- All API testing was performed manually using an HTTP client.
- Database records were verified directly using SQL queries.
- Final validation of state transitions and role permissions was manually tested.

AI was used as a development assistant, not as a replacement for implementation or understanding.
# State Machine

## State Machine Diagram

![State Machine](state_diagram.svg)

---

## Overview

The order lifecycle is implemented using a finite state machine to ensure controlled and valid transitions between states.

The system strictly enforces allowed transitions and rejects invalid updates.

---

## Order States

An order can exist in the following states:

- PLACED
- ACCEPTED
- REJECTED
- PREPARING
- READY_FOR_PICKUP
- PICKED_UP
- DELIVERED
- CANCELLED

---

## Lifecycle Flow

Main flow:

PLACED → ACCEPTED → PREPARING → READY_FOR_PICKUP → PICKED_UP → DELIVERED

Alternative paths:

- PLACED → REJECTED
- PLACED → CANCELLED

Terminal states:

- REJECTED
- DELIVERED
- CANCELLED

Once an order reaches a terminal state, no further transitions are allowed.

---

## Valid Transitions

| Current State       | Allowed Next State(s)          |
|--------------------|--------------------------------|
| PLACED             | ACCEPTED, REJECTED, CANCELLED |
| ACCEPTED           | PREPARING                     |
| PREPARING          | READY_FOR_PICKUP              |
| READY_FOR_PICKUP   | PICKED_UP                     |
| PICKED_UP          | DELIVERED                     |
| REJECTED           | None (Final)                  |
| DELIVERED          | None (Final)                  |
| CANCELLED          | None (Final)                  |

---

## Validation Strategy

Each status update request goes through two validations:

1. Role validation  
2. State transition validation  

If either validation fails, the request is rejected.

Only valid transitions are committed to the database and recorded in the history table.
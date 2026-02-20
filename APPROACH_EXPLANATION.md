# Approach Explanation

## Overview

The system prevents invalid order state transitions by combining a centralized state machine with strict role-based validation.

This ensures that orders follow a predictable and controlled lifecycle.

---

## State Machine Design

The lifecycle is modeled as a finite state machine.

Each state explicitly defines which next states are allowed. Transitions that are not defined are automatically rejected.

This prevents:

- Skipping intermediate states
- Reverting to previous states
- Moving from terminal states
- Jumping directly to final states

All transition rules are centralized to maintain consistency.

---

## Role-Based Authorization

Each user role has clearly defined permissions:

- Customers can cancel orders
- Restaurants can accept, reject, and prepare orders
- Drivers can pick up and deliver orders

If a role attempts an unauthorized action, the request is rejected before checking the transition.

---

## Two-Layer Validation

Every update request follows two steps:

1. Verify role permission
2. Verify valid state transition

Only if both validations pass:

- The order status is updated
- The transition is recorded in the order_status_history table

If validation fails, no database changes occur.

---

## Audit Trail

All successful transitions are stored in a separate history table.

This provides:

- Traceability
- Lifecycle transparency
- Debugging support
- Data integrity

---

## Conclusion

Invalid transitions are prevented through:

- A centralized state machine
- Strict role validation
- Two-step transition verification
- Persistent transition history

This design ensures consistent order lifecycle management and reliable coordination between customers, restaurants, and drivers.
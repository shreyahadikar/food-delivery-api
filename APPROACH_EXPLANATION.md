Overview
This project prevents invalid order state transitions using a structured state machine combined with role-based validation.
The goal is to ensure that orders move through a controlled and predictable lifecycle while preventing unauthorized or logically incorrect updates.

State Machine Strategy
The order lifecycle is modeled as a finite state machine.
Each state explicitly defines which next states are allowed. When a status update request is received, the system:
1.Fetches the current state from the database
2.Checks whether the requested next state is valid
3.Rejects the request if the transition is not allowed

This prevents:
->Skipping states
->Reverting to previous states
->Transitioning from terminal states
->Jumping directly to final states

All transition rules are centralized to keep the logic consistent and maintainable.

Role-Based Validation
In addition to state validation, the system enforces role-based permissions.
Customers can cancel orders (in allowed states)
Restaurants can accept, reject, and prepare orders
Drivers can pick up and deliver orders
A request is processed only if the role is authorized to perform the action.

Two-Layer Validation
Every update follows this sequence:
1.Role validation
2.State transition validation

If either validation fails, the request is rejected and no database changes are made.

If both succeed:
The order status is updated
The transition is recorded in the order_status_history table
Audit Trail

All successful transitions are stored in a separate history table, ensuring:
->Traceability
->Debugging support
->Clear lifecycle tracking

Conclusion
Invalid state transitions are prevented through:
->A centralized state machine
->Strict role-based permissions
->Two-step validation before updates
->Persistent transition history

This approach ensures data integrity, predictable behavior, and proper coordination between customers, restaurants, and drivers.
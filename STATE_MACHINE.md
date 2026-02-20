                                                      Order Lifecycle State Machine

This document describes the order lifecycle and all valid state transitions enforced by the system.
The food delivery system manages the lifecycle of an order using a state machine to ensure consistency, correctness, and prevention of invalid transitions.

ORDER STATES:
An order can exist in one of the following states:
PLACED
ACCEPTED
REJECTED
PREPARING
READY_FOR_PICKUP
PICKED_UP
DELIVERED
CANCELLED

STATE TRANSITION DIAGRAM:
Below is the logical flow of the order lifecycle:
## State Machine Diagram
![State Machine](state_diagram.svg)


Valid Transitions
The system allows only the following transitions:

Current State	  Allowed Next State(s)
PLACED	          ACCEPTED, REJECTED, CANCELLED
ACCEPTED	      PREPARING
PREPARING	      READY_FOR_PICKUP
READY_FOR_PICKUP	PICKED_UP
PICKED_UP	      DELIVERED
REJECTED	      (No further transitions)
DELIVERED	      (Final state)
CANCELLED	      (Final state)

Final States
The following states are terminal (no further transitions allowed):
1.REJECTED
2.DELIVERED
3.CANCELLED
Once an order reaches any of these states, it cannot move to another state.



Role-Based Transition Rules
In addition to state validation, the system enforces role-based permissions.
1.Customer 
Allowed action:
CANCELLED (only when order is in PLACED state)

Customers cannot:
->Accept orders
->Prepare orders
->Deliver orders

2.Restaurant
Allowed actions:
ACCEPTED
REJECTED
PREPARING
READY_FOR_PICKUP

Restaurants cannot:
Deliver orders
Pick up orders
Cancel orders after acceptance

3.Driver
Allowed actions:
PICKED_UP
DELIVERED

Drivers cannot:
Accept or reject orders
Prepare orders
Cancel orders

Transition Validation Process
When a status update request is received, the system performs two validation checks:

Role Validation
The system verifies that the user role is authorized to perform the requested status update.

State Transition Validation
The system verifies that the requested transition is allowed from the current state.

A transition is executed only if both validations succeed.
If either validation fails, the request is rejected with an error response.



Examples of Invalid Transitions
The following examples demonstrate invalid transitions:
PLACED → DELIVERED (skipping intermediate states)
ACCEPTED → DELIVERED
PREPARING → PICKED_UP
DELIVERED → PREPARING
Customer attempting to mark order as DELIVERED
Driver attempting to ACCEPT an order
All such attempts are rejected by the state machine.


Purpose of the State Machine
The state machine ensures:
->Predictable order lifecycle
->No skipped states
->Proper coordination between user roles
->Protection against unauthorized actions
->Data consistency in the database

This design guarantees that the order lifecycle follows real-world business rules and prevents invalid system states.
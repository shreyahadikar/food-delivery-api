package models

type OrderStatus string

const (
	Placed         OrderStatus = "PLACED"
	Accepted       OrderStatus = "ACCEPTED"
	Preparing      OrderStatus = "PREPARING"
	ReadyForPickup OrderStatus = "READY_FOR_PICKUP"
	PickedUp       OrderStatus = "PICKED_UP"
	Delivered      OrderStatus = "DELIVERED"
	Cancelled      OrderStatus = "CANCELLED"
	Rejected       OrderStatus = "REJECTED"
)

type Order struct {
	ID           string      `json:"id"`
	CustomerID   string      `json:"customer_id"`
	RestaurantID string      `json:"restaurant_id"`
	DriverID     *string     `json:"driver_id,omitempty"`
	Status       OrderStatus `json:"status"`
}

type OrderStatusHistory struct {
	OrderID    string      `json:"order_id"`
	FromStatus OrderStatus `json:"from_status"`
	ToStatus   OrderStatus `json:"to_status"`
}

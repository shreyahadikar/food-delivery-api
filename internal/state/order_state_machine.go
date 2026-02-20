package state

import "food-delivery-api/internal/models"

var ValidTransitions = map[models.OrderStatus][]models.OrderStatus{
	models.Placed:         {models.Accepted, models.Rejected, models.Cancelled},
	models.Accepted:       {models.Preparing, models.Cancelled},
	models.Preparing:      {models.ReadyForPickup},
	models.ReadyForPickup: {models.PickedUp},
	models.PickedUp:       {models.Delivered},
}

func CanTransition(from, to models.OrderStatus) bool {
	allowed := ValidTransitions[from]

	for _, status := range allowed {
		if status == to {
			return true
		}
	}

	return false
}

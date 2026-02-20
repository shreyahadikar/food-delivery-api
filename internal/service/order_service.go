package service

import (
	"errors"
	"food-delivery-api/internal/models"
	"food-delivery-api/internal/repository"
	"food-delivery-api/internal/state"
)

type OrderService struct {
	Repo *repository.OrderRepository
}

func NewOrderService(repo *repository.OrderRepository) *OrderService {
	return &OrderService{Repo: repo}
}

func (s *OrderService) CreateOrder(order *models.Order) (*models.Order, error) {

	order.Status = "PLACED"

	createdOrder, err := s.Repo.Create(order)
	if err != nil {
		return nil, err
	}

	return createdOrder, nil
}
func (s *OrderService) UpdateStatus(orderID string, newStatus models.OrderStatus, role string) (*models.Order, error) {

	order, err := s.Repo.GetByID(orderID)
	if err != nil {
		return nil, err
	}

	// Check role-based permission
	if !isRoleAllowed(role, newStatus) {
		return nil, errors.New("role not allowed to perform this action")
	}

	// Check state transition validity
	if !state.CanTransition(order.Status, newStatus) {
		return nil, errors.New("invalid state transition")
	}

	oldStatus := order.Status
	order.Status = newStatus

	// ✅ Handle Update error
	err = s.Repo.Update(order)
	if err != nil {
		return nil, err
	}

	historyEntry := models.OrderStatusHistory{
		OrderID:    order.ID,
		FromStatus: oldStatus,
		ToStatus:   newStatus,
	}

	// ✅ Handle History error
	err = s.Repo.AddHistory(historyEntry)
	if err != nil {
		return nil, err
	}

	return order, nil
}

func isRoleAllowed(role string, status models.OrderStatus) bool {

	rolePermissions := map[string][]models.OrderStatus{
		"customer":   {models.Cancelled},
		"restaurant": {models.Accepted, models.Rejected, models.Preparing, models.ReadyForPickup},
		"driver":     {models.PickedUp, models.Delivered},
	}

	allowedStatuses := rolePermissions[role]

	for _, s := range allowedStatuses {
		if s == status {
			return true
		}
	}

	return false
}

package repository

import (
	"database/sql"
	"errors"
	"food-delivery-api/internal/models"

	"github.com/google/uuid"
)

type OrderRepository struct {
	DB *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{DB: db}
}

func (r *OrderRepository) Create(order *models.Order) (*models.Order, error) {

	order.ID = uuid.New().String()

	query := `
	INSERT INTO orders (id, customer_id, restaurant_id, status)
	VALUES ($1, $2, $3, $4)
	`

	_, err := r.DB.Exec(query, order.ID, order.CustomerID, order.RestaurantID, order.Status)
	if err != nil {
		return nil, err
	}

	return order, nil
}

func (r *OrderRepository) GetByID(id string) (*models.Order, error) {

	query := `
	SELECT id, customer_id, restaurant_id, status
	FROM orders
	WHERE id = $1
	`

	row := r.DB.QueryRow(query, id)

	var order models.Order

	err := row.Scan(&order.ID, &order.CustomerID, &order.RestaurantID, &order.Status)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("order not found")
		}
		return nil, err
	}

	return &order, nil
}

func (r *OrderRepository) Update(order *models.Order) error {

	query := `
	UPDATE orders
	SET status = $1
	WHERE id = $2
	`

	_, err := r.DB.Exec(query, order.Status, order.ID)
	return err
}

func (r *OrderRepository) AddHistory(entry models.OrderStatusHistory) error {

	query := `
	INSERT INTO order_status_history (id, order_id, from_status, to_status)
	VALUES ($1, $2, $3, $4)
	`

	_, err := r.DB.Exec(query,
		uuid.New().String(),
		entry.OrderID,
		entry.FromStatus,
		entry.ToStatus,
	)

	return err
}

func (r *OrderRepository) GetHistory(orderID string) ([]models.OrderStatusHistory, error) {

	query := `
	SELECT order_id, from_status, to_status
	FROM order_status_history
	WHERE order_id = $1
	ORDER BY changed_at ASC
	`

	rows, err := r.DB.Query(query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []models.OrderStatusHistory

	for rows.Next() {
		var entry models.OrderStatusHistory
		err := rows.Scan(&entry.OrderID, &entry.FromStatus, &entry.ToStatus)
		if err != nil {
			return nil, err
		}
		history = append(history, entry)
	}

	return history, nil
}

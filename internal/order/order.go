package order

import (
	"errors"
	"time"
)

var (
	ErrCustomerRequired = errors.New("customer is required")
	ErrNotFound         = errors.New("order not found")
	ErrProductNotFound  = errors.New("product not found")
	ErrNoItems          = errors.New("no order items")
	ErrInvalidQuantity  = errors.New("invalid quantity")
)

type Status string

const StatusPending Status = "pending"

// entity - private to application
type Order struct {
	ID         string      `json:"id"`
	Status     string      `json:"status"`
	Items      []OrderItem `json:"items"`
	CustomerID string      `json:"customer_id"`
	CreatedAt  time.Time   `json:"created_at"`
}

// entity (stored)
type OrderItem struct {
	ID        string    `json:"id"`
	ProductID string    `json:"product_id"`
	OrderID   string    `json:"order_id"`
	Price     int       `json:"price"`
	Quantity  int       `json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
}

// public - payload input (not stored)
type OrderItemInput struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type PlaceOrderRequest struct {
	CustomerID string           `json:"customer_id"`
	Items      []OrderItemInput `json:"items"` // not showing complexity or internal details to consumer
	// OrderItemInput is an implementation detail we want to keep to ourselves
}

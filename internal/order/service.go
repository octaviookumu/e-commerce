package order

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/octaviookumu/myproject/internal/product"
)

type Repository interface {
	Create(context.Context, Order) error
	ByID(context.Context, string) (Order, error)
}

type Service struct {
	repo        Repository
	productRepo product.Repository
}

func NewService(repo Repository, productRepo product.Repository) *Service {
	return &Service{
		repo:        repo,
		productRepo: productRepo,
	}
}

// service methods
func (s *Service) PlaceOrder(ctx context.Context, req PlaceOrderRequest) (Order, error) {
	if req.CustomerID == "" {
		return Order{}, ErrCustomerRequired
	}

	if len(req.Items) == 0 {
		return Order{}, ErrNoItems
	}

	items := []OrderItem{}
	quantities := map[string]int{}
	newID := uuid.New().String()

	// make sure the order has items/products that we actually have
	for _, item := range req.Items {
		if item.Quantity < 1 {
			return Order{}, fmt.Errorf("%w: product %s", ErrInvalidQuantity, item.ProductID)
		}
		p, err := s.productRepo.ByID(ctx, item.ProductID)
		if err != nil {
			if errors.Is(err, product.ErrNotFound) {
				// product does not exist
				return Order{}, fmt.Errorf("%w: %s", ErrProductNotFound, item.ProductID)
			}
			return Order{}, err
		}

		items = append(items, OrderItem{
			ID:        uuid.New().String(),
			OrderID:   newID,
			ProductID: p.ID,
			Price:     p.Price,
			Quantity:  item.Quantity,
			CreatedAt: time.Now().UTC(),
		})

		quantities[p.ID] += item.Quantity
	}

	// reserve stock before creating an order
	// fail as early as possible and notify the item out of stock
	if err := s.productRepo.TakeStock(ctx, quantities); err != nil {
		return Order{}, err
	}

	order := Order{
		ID:         newID,
		CustomerID: req.CustomerID,
		Status:     string(StatusPending),
		Items:      items,
		CreatedAt:  time.Now().UTC(),
	}

	if err := s.repo.Create(ctx, order); err != nil {
		return Order{}, err
	}

	return order, nil
}

func (s *Service) GetOrder(ctx context.Context, id string) (Order, error) {
	order, err := s.repo.ByID(ctx, id)
	if err != nil {
		return Order{}, err
	}

	return order, nil
}

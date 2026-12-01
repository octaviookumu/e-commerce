package user

import (
	"context"
	"fmt"
)

var demoCustomers = []User{
	{ID: "d3aa5733-3c55-42d0-a4ac-ec94ff609791", Name: "Maria"},
}

func Seed(ctx context.Context, userRepo Repository) error {
	for _, user := range demoCustomers {
		if _, err := userRepo.Create(ctx, user); err != nil {
			return fmt.Errorf("seed %s: %w", user.Name, err)
		}
	}
	return nil
}

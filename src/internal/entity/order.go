package entity

import "errors"

// Order represents the Domain Entity / Aggregate Root for an Order.
type Order struct {
	ID         string
	Price      float64
	Tax        float64
	FinalPrice float64
}

// OrderRepository is the boundary interface for data persistence.
type OrderRepository interface {
	Save(order *Order) error
	FindAll() ([]Order, error)
}

// NewOrder is a factory constructor validating and instantiating a new Order.
func NewOrder(id string, price float64, tax float64) (*Order, error) {
	order := &Order{
		ID:    id,
		Price: price,
		Tax:   tax,
	}
	err := order.IsValid()
	if err != nil {
		return nil, err
	}
	return order, nil
}

// IsValid validates business rule invariants.
func (o *Order) IsValid() error {
	if o.ID == "" {
		return errors.New("invalid id: must not be empty")
	}
	if o.Price <= 0 {
		return errors.New("invalid price: must be positive")
	}
	if o.Tax <= 0 {
		return errors.New("invalid tax: must be positive")
	}
	return nil
}

// CalculateFinalPrice calculates the order's final price.
func (o *Order) CalculateFinalPrice() error {
	o.FinalPrice = o.Price + o.Tax
	err := o.IsValid()
	if err != nil {
		return err
	}
	return nil
}

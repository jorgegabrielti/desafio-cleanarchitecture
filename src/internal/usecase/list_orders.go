package usecase

import "github.com/devfullcycle/20-clean-arch/internal/entity"

// ListOrdersOutputDTO holds output serialization data for listed orders.
type ListOrdersOutputDTO struct {
	ID         string  `json:"id"`
	Price      float64 `json:"price"`
	Tax        float64 `json:"tax"`
	FinalPrice float64 `json:"final_price"`
}

// ListOrdersUseCase orchestrates the query to fetch all orders.
type ListOrdersUseCase struct {
	OrderRepository entity.OrderRepository
}

// NewListOrdersUseCase initializes a new ListOrdersUseCase instance.
func NewListOrdersUseCase(orderRepository entity.OrderRepository) *ListOrdersUseCase {
	return &ListOrdersUseCase{
		OrderRepository: orderRepository,
	}
}

// Execute handles the query logic retrieving all orders.
func (u *ListOrdersUseCase) Execute() ([]ListOrdersOutputDTO, error) {
	orders, err := u.OrderRepository.FindAll()
	if err != nil {
		return nil, err
	}

	var dtos []ListOrdersOutputDTO
	for _, order := range orders {
		dtos = append(dtos, ListOrdersOutputDTO{
			ID:         order.ID,
			Price:      order.Price,
			Tax:        order.Tax,
			FinalPrice: order.FinalPrice,
		})
	}
	return dtos, nil
}

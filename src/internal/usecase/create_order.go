package usecase

import (
	"github.com/devfullcycle/20-clean-arch/internal/entity"
	"github.com/devfullcycle/20-clean-arch/pkg/events"
)

// OrderInputDTO is the data container for the use case input parameters.
type OrderInputDTO struct {
	ID    string  `json:"id"`
	Price float64 `json:"price"`
	Tax   float64 `json:"tax"`
}

// OrderOutputDTO is the data container for the use case output result.
type OrderOutputDTO struct {
	ID         string  `json:"id"`
	Price      float64 `json:"price"`
	Tax        float64 `json:"tax"`
	FinalPrice float64 `json:"final_price"`
}

// CreateOrderUseCase orchestrates the order creation workflow.
type CreateOrderUseCase struct {
	OrderRepository entity.OrderRepository
	OrderCreated    events.Event
	EventDispatcher events.EventDispatcher
}

// NewCreateOrderUseCase initializes a new CreateOrderUseCase instance.
func NewCreateOrderUseCase(
	orderRepository entity.OrderRepository,
	orderCreated events.Event,
	eventDispatcher events.EventDispatcher,
) *CreateOrderUseCase {
	return &CreateOrderUseCase{
		OrderRepository: orderRepository,
		OrderCreated:    orderCreated,
		EventDispatcher: eventDispatcher,
	}
}

// Execute processes the business flow for creating a new order.
func (c *CreateOrderUseCase) Execute(input OrderInputDTO) (OrderOutputDTO, error) {
	order, err := entity.NewOrder(input.ID, input.Price, input.Tax)
	if err != nil {
		return OrderOutputDTO{}, err
	}

	err = order.CalculateFinalPrice()
	if err != nil {
		return OrderOutputDTO{}, err
	}

	err = c.OrderRepository.Save(order)
	if err != nil {
		return OrderOutputDTO{}, err
	}

	dto := OrderOutputDTO{
		ID:         order.ID,
		Price:      order.Price,
		Tax:        order.Tax,
		FinalPrice: order.FinalPrice,
	}

	c.OrderCreated.SetPayload(dto)
	err = c.EventDispatcher.Dispatch(c.OrderCreated)
	if err != nil {
		return OrderOutputDTO{}, err
	}

	return dto, nil
}

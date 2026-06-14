package service

import (
	"context"

	"github.com/devfullcycle/20-clean-arch/internal/infra/grpc/pb"
	"github.com/devfullcycle/20-clean-arch/internal/usecase"
)

// OrderService implements the pb.OrderServiceServer gRPC interface.
type OrderService struct {
	pb.UnimplementedOrderServiceServer
	CreateOrderUseCase usecase.CreateOrderUseCase
}

// NewOrderService initializes a new OrderService instance.
func NewOrderService(createOrderUseCase usecase.CreateOrderUseCase) *OrderService {
	return &OrderService{
		CreateOrderUseCase: createOrderUseCase,
	}
}

// CreateOrder handles the gRPC RPC call to execute order creation logic.
func (s *OrderService) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	dto := usecase.OrderInputDTO{
		ID:    req.Id,
		Price: req.Price,
		Tax:   req.Tax,
	}

	output, err := s.CreateOrderUseCase.Execute(dto)
	if err != nil {
		return nil, err
	}

	return &pb.CreateOrderResponse{
		Id:         output.ID,
		Price:      output.Price,
		Tax:        output.Tax,
		FinalPrice: output.FinalPrice,
	}, nil
}

// ListOrders handles the gRPC RPC call to list all orders.
func (s *OrderService) ListOrders(ctx context.Context, req *pb.ListOrdersRequest) (*pb.ListOrdersResponse, error) {
	listOrders := usecase.NewListOrdersUseCase(s.CreateOrderUseCase.OrderRepository)
	output, err := listOrders.Execute()
	if err != nil {
		return nil, err
	}

	var orders []*pb.OrderResponse
	for _, o := range output {
		orders = append(orders, &pb.OrderResponse{
			Id:         o.ID,
			Price:      o.Price,
			Tax:        o.Tax,
			FinalPrice: o.FinalPrice,
		})
	}

	return &pb.ListOrdersResponse{Orders: orders}, nil
}


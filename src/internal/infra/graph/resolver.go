package graph

import (
	"github.com/devfullcycle/20-clean-arch/internal/usecase"
)

// Resolver holds target dependencies for the GraphQL resolvers.
// This structure is customized to inject the application use cases.
type Resolver struct {
	CreateOrderUseCase usecase.CreateOrderUseCase
}

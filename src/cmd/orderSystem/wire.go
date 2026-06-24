//go:build wireinject
// +build wireinject

package main

import (
	"database/sql"

	"github.com/devfullcycle/20-clean-arch/internal/entity"
	"github.com/devfullcycle/20-clean-arch/internal/infra/database"
	"github.com/devfullcycle/20-clean-arch/internal/infra/web"
	"github.com/devfullcycle/20-clean-arch/internal/usecase"
	"github.com/devfullcycle/20-clean-arch/pkg/events"
	"github.com/google/wire"
)

var setRepositoryDependency = wire.NewSet(
	database.NewOrderRepository,
	wire.Bind(new(entity.OrderRepository), new(*database.OrderRepository)),
)

var setEventInterfaceDependency = wire.NewSet(
	events.NewOrderCreated,
	wire.Bind(new(events.Event), new(*events.OrderCreated)),
)

func NewCreateOrderUseCase(db *sql.DB, eventDispatcher events.EventDispatcher) *usecase.CreateOrderUseCase {
	wire.Build(
		setRepositoryDependency,
		setEventInterfaceDependency,
		usecase.NewCreateOrderUseCase,
	)
	return &usecase.CreateOrderUseCase{}
}

func NewWebOrderHandler(db *sql.DB, eventDispatcher events.EventDispatcher) *web.WebOrderHandler {
	wire.Build(
		setRepositoryDependency,
		setEventInterfaceDependency,
		web.NewWebOrderHandler,
	)
	return &web.WebOrderHandler{}
}

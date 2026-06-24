package main

import (
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/devfullcycle/20-clean-arch/configs"
	"github.com/devfullcycle/20-clean-arch/internal/infra/event_handler"
	"github.com/devfullcycle/20-clean-arch/internal/infra/graph"
	"github.com/devfullcycle/20-clean-arch/internal/infra/grpc/pb"
	"github.com/devfullcycle/20-clean-arch/internal/infra/grpc/service"
	"github.com/devfullcycle/20-clean-arch/internal/infra/web/webserver"
	"github.com/devfullcycle/20-clean-arch/pkg/events"
	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// 1. Load configuration using Viper
	cfg, err := configs.LoadConfig(".")
	if err != nil {
		panic(fmt.Sprintf("Failed to load configs: %v", err))
	}

	fmt.Println("Configurations successfully loaded.")

	// 2. Setup Database connection with retries (Wait for DB)
	dataSourceName := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", 
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)
	
	var db *sql.DB
	fmt.Println("Connecting to Database...")
	for i := 0; i < 30; i++ {
		db, err = sql.Open(cfg.DBDriver, dataSourceName)
		if err == nil {
			err = db.Ping()
			if err == nil {
				break
			}
		}
		fmt.Printf("Database not ready yet, retrying in 2 seconds... (Attempt %d/30)\n", i+1)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		panic(fmt.Sprintf("Could not connect to database after retries: %v", err))
	}
	defer db.Close()
	fmt.Printf("Database connection initialized using driver: %s\n", cfg.DBDriver)

	// 3. Run migrations automatically
	runMigrations(cfg)

	// 4. Connect to RabbitMQ with retries
	var rabbitMQChan *amqp.Channel
	fmt.Println("Connecting to RabbitMQ...")
	for i := 0; i < 30; i++ {
		rabbitMQChan, err = GetRabbitMQChannel(cfg)
		if err == nil {
			break
		}
		fmt.Printf("RabbitMQ not ready yet, retrying in 2 seconds... (Attempt %d/30)\n", i+1)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		panic(fmt.Sprintf("Could not connect to RabbitMQ after retries: %v", err))
	}
	defer rabbitMQChan.Close()
	fmt.Println("Successfully connected to RabbitMQ.")

	// 5. Initialize Event Dispatcher and Register handler
	eventDispatcher := events.NewEventDispatcher()
	orderCreatedHandler := event_handler.NewOrderCreatedHandler(rabbitMQChan)
	eventDispatcher.Register("OrderCreated", orderCreatedHandler)

	// 6. Initialize Use Case and Web Order Handler via Wire
	createOrderUseCase := NewCreateOrderUseCase(db, eventDispatcher)
	webOrderHandler := NewWebOrderHandler(db, eventDispatcher)

	// 7. Start Web Server (Chi-based) in a goroutine
	webserver := webserver.NewWebServer(cfg.WebServerPort)
	webserver.AddHandler("POST", "/order", webOrderHandler.Create)
	webserver.AddHandler("GET", "/order", webOrderHandler.List)
	fmt.Printf("Starting Web Server on port %s...\n", cfg.WebServerPort)
	go webserver.Start()

	// 8. Start gRPC Server in a goroutine
	grpcServer := grpc.NewServer()
	createOrderService := service.NewOrderService(*createOrderUseCase)
	pb.RegisterOrderServiceServer(grpcServer, createOrderService)
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", cfg.GRPCServerPort)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Starting gRPC Server on port %s...\n", cfg.GRPCServerPort)
	go grpcServer.Serve(lis)

	// 9. Start GraphQL Server (blocking main thread)
	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{
		CreateOrderUseCase: *createOrderUseCase,
	}}))
	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", srv)

	fmt.Printf("Starting GraphQL Server on port %s...\n", cfg.GraphQLServerPort)
	err = http.ListenAndServe(cfg.GraphQLServerPort, nil)
	if err != nil {
		panic(err)
	}
}

func runMigrations(cfg *configs.Conf) {
	databaseURL := fmt.Sprintf("mysql://%s:%s@tcp(%s:%s)/%s?multiStatements=true",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	m, err := migrate.New("file://sql/migrations", databaseURL)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize migrations: %v", err))
	}
	
	err = m.Up()
	if err != nil && err != migrate.ErrNoChange {
		panic(fmt.Sprintf("Failed to apply migrations: %v", err))
	}

	fmt.Println("Database migrations successfully applied.")
}

func GetRabbitMQChannel(cfg *configs.Conf) (*amqp.Channel, error) {
	connStr := fmt.Sprintf("amqp://%s:%s@%s:%s/", 
		cfg.RabbitMQUser, cfg.RabbitMQPassword, cfg.RabbitMQHost, cfg.RabbitMQPort)
	conn, err := amqp.Dial(connStr)
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}
	return ch, nil
}

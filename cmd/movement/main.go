package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"

	"museum/config"
	movementAPI "museum/internal/movement/api"
	"museum/internal/movement/clients"
	"museum/internal/movement/producer"
	"museum/internal/movement/service"
	"museum/internal/movement/storage"
	"museum/internal/pb/movement_api"

	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига: %v", err))
	}

	connString := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.MovementDatabase.Username,
		cfg.MovementDatabase.Password,
		cfg.MovementDatabase.Host,
		cfg.MovementDatabase.Port,
		cfg.MovementDatabase.DBName,
		cfg.MovementDatabase.SSLMode,
	)

	movementStorage, err := storage.NewMovementStorage(connString)
	if err != nil {
		panic(fmt.Sprintf("ошибка подключения к бд: %v", err))
	}

	catalogClient, err := clients.NewCatalogClient(cfg.CatalogService.GRPCAddr)
	if err != nil {
		panic(fmt.Sprintf("ошибка подключения к catalog-service: %v", err))
	}

	kafkaBrokers := []string{fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)}
	kafkaProducer := producer.NewKafkaProducer(kafkaBrokers, cfg.Kafka.LocationChangedTopic)

	movementService := service.NewMovementService(movementStorage, movementStorage, catalogClient, kafkaProducer)
	apiServer := movementAPI.NewMovementServiceAPI(movementService)

	go func() {
		err := runGRPCServer(apiServer)
		if err != nil {
			panic(fmt.Sprintf("ошибка запуска grpc сервера: %v", err))
		}
	}()

	err = runGatewayServer()
	if err != nil {
		panic(fmt.Sprintf("ошибка запуска http сервера: %v", err))
	}
}

func runGRPCServer(apiServer *movementAPI.MovementServiceAPI) error {
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer()
	movement_api.RegisterMovementServiceServer(grpcServer, apiServer)

	slog.Info("movement gRPC server listening on :50052")
	return grpcServer.Serve(lis)
}

func runGatewayServer() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	swaggerPath := os.Getenv("swaggerPath")
	if _, err := os.Stat(swaggerPath); os.IsNotExist(err) {
		panic(fmt.Errorf("swagger file not found: %s", swaggerPath))
	}

	router := chi.NewRouter()
	router.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, swaggerPath)
	})

	router.Get("/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
	))

	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	err := movement_api.RegisterMovementServiceHandlerFromEndpoint(ctx, mux, ":50052", opts)
	if err != nil {
		return err
	}

	router.Mount("/", mux)

	slog.Info("movement HTTP gateway listening on :8082")
	return http.ListenAndServe(":8082", withCORS(router))
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

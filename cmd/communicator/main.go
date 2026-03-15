package main

import (
	"fmt"
	"log"
	"net"

	"github.com/joho/godotenv"
	"github.com/ssg/ssg-communicator/internal/config"
	"github.com/ssg/ssg-communicator/internal/handlers"
	"github.com/ssg/ssg-communicator/internal/pb"
	"github.com/ssg/ssg-communicator/internal/services"
	"google.golang.org/grpc"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()

	emailService := services.NewEmailService(cfg.SMTP)
	communicatorServer := handlers.NewCommunicatorServer(emailService)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.Port))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterCommunicatorServer(grpcServer, communicatorServer)

	log.Printf("Starting communicator gRPC server on port %s", cfg.Port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

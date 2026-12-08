package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"simple-webser/internal/credential"
	"simple-webser/internal/storage/postgres"
	credentialv1 "simple-webser/proto/credential/v1"
	"syscall"
	"time"

	"google.golang.org/grpc"
)

func main() {
	db, err := postgres.Connect(os.Getenv("CONNECTION_STRING"))

	if err != nil {
		log.Fatal(err)
	}
	userRepository := postgres.NewUserRepository(db)
	credentialService := credential.NewService(userRepository)
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(credential.RequestIDInterceptor))
	credentialv1.RegisterCredentialServiceServer(grpcServer, credential.NewServer(credentialService))

	// 1. Set up signal context for SIGINT (Ctrl+C) and SIGTERM (Docker/K8s stop)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 2. Start serving in a goroutine
	go func() {
		log.Println("Credential Service listening on :50051")
		if err := grpcServer.Serve(listener); err != nil {
			log.Printf("gRPC server error: %v", err)
			stop()
		}
	}()

	// 3. Block until signal arrives
	<-ctx.Done()
	stop() // Allow second Ctrl+C to force exit immediately
	log.Println("Shutting down Credential Service gracefully...")

	// 4. GracefulStop blocks until all RPCs finish; wrap with a 10s timeout fallback
	stopped := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(stopped)
	}()

	select {
	case <-stopped:
		log.Println("Credential Service stopped cleanly")
	case <-time.After(10 * time.Second):
		log.Println("Graceful shutdown timed out; forcing stop")
		grpcServer.Stop()
	}

}

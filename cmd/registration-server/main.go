// @title Registration API
// @version 1.0
// @description API for the registration server.
// @host localhost:8080
// @BasePath /
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	_ "simple-webser/docs"
	"simple-webser/internal/auth"
	"simple-webser/internal/registration"
	"simple-webser/internal/serviceconfig"
	_ "simple-webser/internal/storage/postgres"
	credentialv1 "simple-webser/proto/credential/v1"
	"syscall"
	"time"

	httpSwagger "github.com/swaggo/http-swagger"
	"go.temporal.io/sdk/client"
	"google.golang.org/grpc"
)

func main() {
	router := http.NewServeMux()
	transportCredentials, err := serviceconfig.CredentialTransportCredentials()
	if err != nil {
		log.Fatalf("Failed to configure credential service transport: %v", err)
	}
	conn, err := grpc.NewClient(os.Getenv("CREDENTIAL_ADDRESS"), grpc.WithTransportCredentials(transportCredentials))
	if err != nil {
		log.Fatalf("Failed to connect to credential service: %v", err)
	}
	defer conn.Close()

	//declare temporal client
	temporalOptions, err := serviceconfig.TemporalClientOptions()
	if err != nil {
		log.Fatalf("Failed to configure Temporal client: %v", err)
	}
	temporalClient, err := client.Dial(temporalOptions)
	if err != nil {
		log.Fatal(err)
	}
	defer temporalClient.Close()

	credentialClient := credentialv1.NewCredentialServiceClient(conn)

	registrationService := registration.NewService(
		credentialClient,
		temporalClient,
	)

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Println("WARNING: JWT_SECRET not set, using development fallback secret")
		jwtSecret = "dev-secret-change-me"
	}
	tokenManager, err := auth.NewTokenManager(jwtSecret, time.Hour)
	if err != nil {
		log.Fatalf("Failed to initialize token manager: %v", err)
	}

	router.Handle("GET /swagger/", httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/swagger/doc.json"),
	))

	// healthHandler godoc
	// @Summary Health check
	// @Produce json
	// @Success 200 {object} HealthResponse
	// @Router /health [get]
	router.HandleFunc("GET /health", registration.HealthHandler)

	router.HandleFunc("POST /signin", registration.SignInHandler(registrationService, tokenManager))

	// SignUpHandler godoc
	// @Summary      User Sign Up
	// @Description  Register new user via gRPC
	// @Tags         auth
	// @Accept       json
	// @Produce      json
	// @Param        request body SignUpRequest true "Registration Credentials"
	// @Success      201 {object} map[string]string
	// @Failure      400 {string} string "Bad Request"
	// @Failure      500 {string} string "Internal Server Error"
	// @Router       /signup [post]
	router.HandleFunc("POST /signup", registration.SignUpHandler(registrationService))

	router.HandleFunc("POST /otp/resend", registration.ResendOTPHandler(registrationService))

	router.HandleFunc("POST /otp/verify", registration.VerifyOTPHandler(registrationService))

	router.Handle("GET /userprofile", registration.AuthMiddleware(tokenManager)(registration.UserProfileHandler(registrationService)))

	// 1. Set up signal context for SIGINT (Ctrl+C) and SIGTERM (Docker/K8s stop)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 2. Configure http.Server with your middleware-wrapped router
	server := &http.Server{
		Addr:    ":8080",
		Handler: registration.RequestIDMiddleware(router),
	}

	// 3. Start listening in a separate goroutine
	go func() {
		log.Println("Server is running on port 8080")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Server error: %v", err)
			stop()
		}
	}()

	// 4. Wait until a termination signal arrives
	<-ctx.Done()
	stop()
	log.Println("Sutting down server gracefully...")

	// 5. Give active requests up to 10 seconds to finish
	shutdonwCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdonwCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped cleanly")
}

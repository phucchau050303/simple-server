// @title Registration API
// @version 1.0
// @description API for the registration server.
// @host localhost:8080
// @BasePath /
package main

import (
	"log"
	"net/http"
	"os"
	_ "simple-webser/docs"
	"simple-webser/internal/auth"
	"simple-webser/internal/registration"
	_ "simple-webser/internal/storage/postgres"
	credentialv1 "simple-webser/proto/credential/v1"
	"time"

	httpSwagger "github.com/swaggo/http-swagger"
	"go.temporal.io/sdk/client"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	router := http.NewServeMux()
	conn, err := grpc.NewClient(os.Getenv("CREDENTIAL_ADDRESS"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to credential service: %v", err)
	}
	defer conn.Close()

	//declare temporal client
	temporalClient, err := client.Dial(client.Options{
		HostPort: os.Getenv("TEMPORAL_ADDRESS"),
	})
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

	log.Println("Server is running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", registration.RequestIDMiddleware(router)))
}

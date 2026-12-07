package registration

import (
	"encoding/json"
	"net/http"
	"simple-webser/internal/auth"
	"strconv"
	"time"
)

type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

type SignUpRequest struct {
	Email    string `json:"email" example:"user@example.com"`
	Password string `json:"password" example:"password123!"`
}

type VerifyOTPRequest struct {
	UserID int    `json:"userId"`
	OTP    string `json:"otp"`
}

type ResendOTPRequest struct {
	UserID int `json:"userId"`
}

func HealthHandler(w http.ResponseWriter, r *http.Request) { //function must have w http.ResponseWrite and r *http.Request
	w.Header().Set("Content-Type", "application/json") // Set the Header - Content type to application/json

	// w.WriteHeader(http.StatusOK) // Set the status code

	response := HealthResponse{ // Initialise response
		Status:    "OK",
		Timestamp: time.Now(),
	}

	json.NewEncoder(w).Encode(response) // Encode the response to w json

}

func ResendOTPHandler(registrationService CredentialService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req ResendOTPRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		if req.UserID <= 0 {
			http.Error(w, "userId is required", http.StatusBadRequest)
			return
		}

		if err := registrationService.ResendOTP(
			r.Context(),
			req.UserID,
		); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "OTP resend requested",
		})
	}
}

func VerifyOTPHandler(registrationService CredentialService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req VerifyOTPRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		if req.UserID <= 0 || req.OTP == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "userId and otp are required",
			})
			return
		}

		response, err := registrationService.VerifyOTP(
			r.Context(),
			req.UserID,
			req.OTP,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !response.GetIsValid() {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]any{
				"verified": false,
				"message":  response.GetMessage(),
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{
			"verified": true,
			"message":  "OTP is correct; account verified successfully",
		})
	}
}

func SignUpHandler(registrationService CredentialService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requestLog := RequestLogger(r)
		w.Header().Set("Content-Type", "application/json") //set content type in header

		//check if right method is sent
		requestLog.Println("checking if POST method is sent")
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			response := map[string]string{
				"error": "method not allowed",
			}
			json.NewEncoder(w).Encode(response)
			return
		}

		//initialise request body struct
		var reqBody SignUpRequest

		//decode request body from front end
		requestLog.Println("Decoding request body from front end")
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			//http.Error(w, "invalid request body", http.StatusBadRequest)
			requestLog.Println("Decoding failed, invalid request body")
			w.WriteHeader(http.StatusBadRequest)
			response := map[string]string{
				"error": "invalid request body",
			}
			json.NewEncoder(w).Encode(response)
			return
		}

		requestLog.Println("Creating user credentials")

		signUpResponse, err := registrationService.SignUp(
			r.Context(),
			reqBody.Email,
			reqBody.Password,
		)
		if err != nil || !signUpResponse.GetIsValid() {
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": signUpResponse.GetMessage()})
			return
		}
		userID, err := strconv.Atoi(signUpResponse.GetUserId())
		if err != nil {
			http.Error(w, "invalid user ID returned by credential service", http.StatusInternalServerError)
			return
		}

		requestLog.Println("Starting temporal workflow to register user")
		if err := registrationService.StartRegistration(
			r.Context(),
			userID,
			reqBody.Email,
		); err != nil {
			requestLog.Printf("failed to start registration service: %v", err)

			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"error": err.Error(),
			})
			return
		}

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"message":" user created succesfully"}`))
		requestLog.Println("User created succesfully")
	}
}

func SignInHandler(registrationService CredentialService, tokens *auth.TokenManager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requestLog := RequestLogger(r)
		w.Header().Set("Content-Type", "application/json")

		//check if the right method is sent
		if r.Method != http.MethodPost {
			//http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			w.WriteHeader(http.StatusMethodNotAllowed)
			response := map[string]string{
				"error": "method not allowed",
			}
			json.NewEncoder(w).Encode(response)
			return
		}

		//declare and initialise request body struct
		var reqBody struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		//decode the request body from front end and check if it is valid
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			//http.Error(w, "invalid request body", http.StatusBadRequest)
			requestLog.Println("Decoding failed, invalid request body")
			w.WriteHeader(http.StatusBadRequest)
			response := map[string]string{
				"error": "invalid request body",
			}
			json.NewEncoder(w).Encode(response)
			return
		}

		//call SignIn funciton from credential service
		grpcResponse, err := registrationService.SignIn(
			r.Context(),
			reqBody.Email,
			reqBody.Password,
		)

		// if error is thrown, return error
		if err != nil {
			requestLog.Printf("gRPC call failed: %v", err)
			//http.Error(w, fmt.Sprintf("gRPC call failed, internal service error: %v", err), http.StatusInternalServerError)
			w.WriteHeader(http.StatusInternalServerError)
			response := map[string]string{
				"error": err.Error(),
			}
			json.NewEncoder(w).Encode(response)
			return
		}

		//if response is invalid, return 401 unauthorised
		if !grpcResponse.GetIsValid() {
			requestLog.Printf("Response from gRPC is invalid: %s", grpcResponse.GetMessage())
			w.WriteHeader(http.StatusUnauthorized)
			response := map[string]string{
				"error": grpcResponse.GetMessage(),
			}
			json.NewEncoder(w).Encode(response)
			return
		}

		userID, err := strconv.Atoi(grpcResponse.GetUserId())
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "invalid user ID returned by credential service",
			})
			return
		}

		token, err := tokens.GenerateToken(userID, reqBody.Email)
		if err != nil {
			requestLog.Printf("failed to generate JWT: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "failed to issue access token",
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "succesfully logged in",
			"token":   token,
		})
	}
}

func UserProfileHandler(registrationService CredentialService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(map[string]string{"error": "method not allowed"})
			return
		}

		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
			return
		}

		profile, err := registrationService.GetProfile(r.Context(), userID)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		if !profile.GetIsValid() {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{"error": profile.GetMessage()})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{
			"userId":    profile.GetUserId(),
			"email":     profile.GetEmail(),
			"createdAt": profile.GetCreatedAt(),
		})
	}
}

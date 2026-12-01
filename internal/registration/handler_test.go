package registration

// func TestStartRegistration(t *testing.T) {
// 	ctrl := gomock.NewController(t)
// 	defer ctrl.Finish()

// 	mockRepo := registrationmocks.NewMockCredentialService(ctrl)

// 	mockRepo.EXPECT().
// 		StartRegistration(gomock.Any(), "test100@example.com", "Password123!").
// 		Return(nil)

// 	requestBody := strings.NewReader(`{
// 	"email": "test100@example.com",
// 	"password": "Password123!"
// 	}`)

// 	req := httptest.NewRequest(
// 		http.MethodPost,
// 		"/signup",
// 		requestBody,
// 	)

// 	recorder := httptest.NewRecorder()

// 	SignUpHandler(mockRepo)(recorder, req)

// 	if recorder.Code != http.StatusCreated {
// 		t.Fatalf("expected status %d, got %d",
// 			http.StatusCreated,
// 			recorder.Code,
// 		)
// 	}
// }

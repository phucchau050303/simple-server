package credential

import (
	"context"

	credentialv1 "simple-webser/proto/credential/v1"
)

type Server struct {
	credentialv1.UnimplementedCredentialServiceServer

	service Service
}

func NewServer(service Service) *Server {
	return &Server{service: service}
}

func (s *Server) SignIn(ctx context.Context, req *credentialv1.SignInRequest) (*credentialv1.SignInResponse, error) {
	return s.service.SignIn(ctx, req.Email, req.Password)
}

func (s *Server) SignUp(ctx context.Context, req *credentialv1.SignUpRequest) (*credentialv1.SignUpResponse, error) {
	return s.service.SignUp(ctx, req.Email, req.Password)
}

func (s *Server) CreateProspect(
	ctx context.Context,
	req *credentialv1.CreateProspectRequest,
) (*credentialv1.CreateProspectResponse, error) {
	return s.service.CreateProspect(ctx, int(req.GetUserId()), req.GetOtp())
}

func (s *Server) UpdateProspect(
	ctx context.Context,
	req *credentialv1.UpdateProspectRequest,
) (*credentialv1.UpdateProspectResponse, error) {
	if err := s.service.UpdateProspect(ctx, int(req.GetUserId()), req.GetOtp()); err != nil {
		return &credentialv1.UpdateProspectResponse{IsValid: false, Message: err.Error()}, nil
	}
	return &credentialv1.UpdateProspectResponse{IsValid: true, Message: "prospect updated successfully"}, nil
}

func (s *Server) VerifyProspect(
	ctx context.Context,
	req *credentialv1.VerifyProspectRequest,
) (*credentialv1.VerifyProspectResponse, error) {
	if err := s.service.VerifyProspect(ctx, int(req.GetUserId()), req.GetOtp()); err != nil {
		return &credentialv1.VerifyProspectResponse{IsValid: false, Message: err.Error()}, nil
	}
	return &credentialv1.VerifyProspectResponse{IsValid: true, Message: "prospect verified successfully"}, nil
}

func (s *Server) DeleteUnverifiedUser(
	ctx context.Context,
	req *credentialv1.DeleteUnverifiedUserRequest,
) (*credentialv1.DeleteUnverifiedUserResponse, error) {
	if err := s.service.DeleteUnverifiedUser(ctx, int(req.GetUserId())); err != nil {
		return &credentialv1.DeleteUnverifiedUserResponse{IsValid: false, Message: err.Error()}, nil
	}
	return &credentialv1.DeleteUnverifiedUserResponse{IsValid: true, Message: "unverified user deleted successfully"}, nil
}

func (s *Server) GetProfile(
	ctx context.Context,
	req *credentialv1.GetProfileRequest,
) (*credentialv1.GetProfileResponse, error) {
	return s.service.GetProfile(ctx, int(req.GetUserId()))
}

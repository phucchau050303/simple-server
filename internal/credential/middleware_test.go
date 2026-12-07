package credential

import (
	"context"
	"errors"
	"log"
	"regexp"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type testServerTransportStream struct {
	method       string
	header       metadata.MD
	setHeaderErr error
}

func (s *testServerTransportStream) Method() string {
	return s.method
}

func (s *testServerTransportStream) SetHeader(md metadata.MD) error {
	if s.setHeaderErr != nil {
		return s.setHeaderErr
	}
	s.header = metadata.Join(s.header, md)
	return nil
}

func (s *testServerTransportStream) SendHeader(md metadata.MD) error {
	return s.SetHeader(md)
}

func (s *testServerTransportStream) SetTrailer(metadata.MD) error {
	return nil
}

func TestRequestIDInterceptor(t *testing.T) {
	stream := &testServerTransportStream{method: "/credential.v1.CredentialService/SignIn"}
	ctx := grpc.NewContextWithServerTransportStream(context.Background(), stream)
	request := "request"
	expectedResponse := "response"
	handlerCalled := false

	response, err := RequestIDInterceptor(
		ctx,
		request,
		&grpc.UnaryServerInfo{FullMethod: stream.method},
		func(handlerCtx context.Context, gotRequest interface{}) (interface{}, error) {
			handlerCalled = true
			if gotRequest != request {
				t.Errorf("expected request %q, got %v", request, gotRequest)
			}

			requestID, ok := handlerCtx.Value(requestLoggerKey{}).(string)
			if !ok {
				t.Fatal("expected request ID in handler context")
			}
			if matched, _ := regexp.MatchString(`^[0-9a-f]{16}$`, requestID); !matched {
				t.Errorf("expected 16-character hexadecimal request ID, got %q", requestID)
			}
			if got := stream.header.Get("x-request-id"); len(got) != 1 || got[0] != requestID {
				t.Errorf("expected request ID %q in response metadata, got %v", requestID, got)
			}
			if got := RequestLogger(handlerCtx).Prefix(); got != "[request_id="+requestID+"] " {
				t.Errorf("expected request logger prefix for %q, got %q", requestID, got)
			}

			return expectedResponse, nil
		},
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !handlerCalled {
		t.Fatal("expected handler to be called")
	}
	if response != expectedResponse {
		t.Errorf("expected response %q, got %v", expectedResponse, response)
	}
}

func TestRequestIDInterceptorReturnsHeaderError(t *testing.T) {
	wantErr := errors.New("failed to set response header")
	stream := &testServerTransportStream{setHeaderErr: wantErr}
	ctx := grpc.NewContextWithServerTransportStream(context.Background(), stream)
	handlerCalled := false

	response, err := RequestIDInterceptor(
		ctx,
		nil,
		&grpc.UnaryServerInfo{},
		func(context.Context, interface{}) (interface{}, error) {
			handlerCalled = true
			return "response", nil
		},
	)
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected header error %v, got %v", wantErr, err)
	}
	if response != nil {
		t.Errorf("expected nil response when setting header fails, got %v", response)
	}
	if handlerCalled {
		t.Error("handler should not be called when setting the header fails")
	}
}

func TestRequestIDInterceptorReturnsHandlerResult(t *testing.T) {
	stream := &testServerTransportStream{}
	ctx := grpc.NewContextWithServerTransportStream(context.Background(), stream)
	wantResponse := "handler response"
	wantErr := errors.New("handler failed")

	response, err := RequestIDInterceptor(
		ctx,
		nil,
		&grpc.UnaryServerInfo{},
		func(handlerCtx context.Context, _ interface{}) (interface{}, error) {
			if _, ok := handlerCtx.Value(requestLoggerKey{}).(string); !ok {
				t.Error("expected request ID in handler context")
			}
			return wantResponse, wantErr
		},
	)
	if response != wantResponse {
		t.Errorf("expected response %q, got %v", wantResponse, response)
	}
	if !errors.Is(err, wantErr) {
		t.Errorf("expected handler error %v, got %v", wantErr, err)
	}
}

func TestRequestLoggerUsesRequestIDFromContext(t *testing.T) {
	ctx := context.WithValue(context.Background(), requestLoggerKey{}, "request-123")

	logger := RequestLogger(ctx)
	if got, want := logger.Prefix(), "[request_id=request-123] "; got != want {
		t.Errorf("expected logger prefix %q, got %q", want, got)
	}
	if logger.Flags() != log.Flags() {
		t.Errorf("expected logger flags %d, got %d", log.Flags(), logger.Flags())
	}
}

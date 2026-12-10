package serviceconfig

import (
	"crypto/tls"
	"fmt"
	"os"
	"strconv"

	"go.temporal.io/sdk/client"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

func CredentialTransportCredentials() (credentials.TransportCredentials, error) {
	useTLS := false
	if value := os.Getenv("CREDENTIAL_TLS"); value != "" {
		var err error
		useTLS, err = strconv.ParseBool(value)
		if err != nil {
			return nil, fmt.Errorf("parse CREDENTIAL_TLS: %w", err)
		}
	}

	if useTLS {
		return credentials.NewTLS(&tls.Config{}), nil
	}

	return insecure.NewCredentials(), nil
}

func TemporalClientOptions() (client.Options, error) {
	options := client.Options{
		HostPort: os.Getenv("TEMPORAL_ADDRESS"),
	}

	if namespace := os.Getenv("TEMPORAL_NAMESPACE"); namespace != "" {
		options.Namespace = namespace
	}

	apiKey := os.Getenv("TEMPORAL_API_KEY")
	if apiKey != "" {
		if options.Namespace == "" {
			return client.Options{}, fmt.Errorf("TEMPORAL_NAMESPACE is required when TEMPORAL_API_KEY is set")
		}
		options.Credentials = client.NewAPIKeyStaticCredentials(apiKey)
	}

	return options, nil
}

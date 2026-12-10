package serviceconfig

import "testing"

func TestCredentialTransportCredentials(t *testing.T) {
	tests := []struct {
		name             string
		value            string
		wantSecurityMode string
		wantErr          bool
	}{
		{name: "unset defaults to insecure", value: "", wantSecurityMode: "insecure"},
		{name: "TLS enabled", value: "true", wantSecurityMode: "tls"},
		{name: "invalid value", value: "sometimes", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("CREDENTIAL_TLS", tt.value)

			transportCredentials, err := CredentialTransportCredentials()
			if (err != nil) != tt.wantErr {
				t.Fatalf("CredentialTransportCredentials() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if got := transportCredentials.Info().SecurityProtocol; got != tt.wantSecurityMode {
				t.Errorf("SecurityProtocol = %q, want %q", got, tt.wantSecurityMode)
			}
		})
	}
}

func TestTemporalClientOptions(t *testing.T) {
	t.Setenv("TEMPORAL_ADDRESS", "temporal.example:7233")
	t.Setenv("TEMPORAL_NAMESPACE", "registration.example")
	t.Setenv("TEMPORAL_API_KEY", "test-api-key")

	options, err := TemporalClientOptions()
	if err != nil {
		t.Fatalf("TemporalClientOptions() error = %v", err)
	}
	if options.HostPort != "temporal.example:7233" {
		t.Errorf("HostPort = %q, want %q", options.HostPort, "temporal.example:7233")
	}
	if options.Namespace != "registration.example" {
		t.Errorf("Namespace = %q, want %q", options.Namespace, "registration.example")
	}
	if options.Credentials == nil {
		t.Error("Credentials is nil, want API key credentials")
	}
}

func TestTemporalClientOptionsWithoutAPIKey(t *testing.T) {
	t.Setenv("TEMPORAL_ADDRESS", "temporal:7233")
	t.Setenv("TEMPORAL_NAMESPACE", "")
	t.Setenv("TEMPORAL_API_KEY", "")

	options, err := TemporalClientOptions()
	if err != nil {
		t.Fatalf("TemporalClientOptions() error = %v", err)
	}
	if options.HostPort != "temporal:7233" {
		t.Errorf("HostPort = %q, want %q", options.HostPort, "temporal:7233")
	}
	if options.Credentials != nil {
		t.Error("Credentials is not nil, want no API key credentials for local Temporal")
	}
}

func TestTemporalAPIKeyRequiresNamespace(t *testing.T) {
	t.Setenv("TEMPORAL_ADDRESS", "temporal.example:7233")
	t.Setenv("TEMPORAL_NAMESPACE", "")
	t.Setenv("TEMPORAL_API_KEY", "test-api-key")

	if _, err := TemporalClientOptions(); err == nil {
		t.Fatal("TemporalClientOptions() error = nil, want missing namespace error")
	}
}

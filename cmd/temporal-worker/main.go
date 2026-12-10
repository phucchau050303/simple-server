package main

import (
	"log"
	"os"
	"simple-webser/internal/serviceconfig"
	"simple-webser/internal/workflow"
	credentialv1 "simple-webser/proto/credential/v1"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"google.golang.org/grpc"
)

func main() {
	temporalOptions, err := serviceconfig.TemporalClientOptions()
	if err != nil {
		log.Fatalf("Failed to configure Temporal client: %v", err)
	}
	temporalClient, err := client.Dial(temporalOptions)
	if err != nil {
		log.Fatal(err)
	}
	defer temporalClient.Close()

	credentialAddress := os.Getenv("CREDENTIAL_ADDRESS")

	transportCredentials, err := serviceconfig.CredentialTransportCredentials()
	if err != nil {
		log.Fatalf("Failed to configure credential service transport: %v", err)
	}
	conn, err := grpc.NewClient(credentialAddress, grpc.WithTransportCredentials(transportCredentials))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	credentialClient := credentialv1.NewCredentialServiceClient(conn)

	w := worker.New(temporalClient, workflow.RegistrationTaskQueue, worker.Options{})

	w.RegisterWorkflow(workflow.RegistrationWorkflow)
	w.RegisterActivity(workflow.NewActivities(credentialClient))

	err = w.Run(worker.InterruptCh())
	if err != nil {
		log.Fatal(err)
	}

}

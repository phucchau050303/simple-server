package main

import (
	"log"
	"os"
	"simple-webser/internal/workflow"
	credentialv1 "simple-webser/proto/credential/v1"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	temporalAddress := os.Getenv("TEMPORAL_ADDRESS")
	temporalClient, err := client.Dial(client.Options{HostPort: temporalAddress})
	if err != nil {
		log.Fatal(err)
	}
	defer temporalClient.Close()

	credentialAddress := os.Getenv("CREDENTIAL_ADDRESS")

	conn, err := grpc.NewClient(credentialAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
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

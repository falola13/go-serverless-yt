package main

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/falola13/go-serverless/pkg/handlers"
)

var dynaClient *dynamodb.Client

func main() {
	region := os.Getenv("AWS_REGION")
	awsSession, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(region),
	)
	if err != nil {
		return
	}
	dynaClient = dynamodb.NewFromConfig(awsSession)
	lambda.Start(handler)
}

const tableName = "go-serverless"

func handler(ctx context.Context, req events.APIGatewayProxyRequest) (*events.APIGatewayProxyResponse, error) {
	fmt.Printf("Method: %s, Path: %s, Body: %s\n", req.HTTPMethod, req.Path, req.Body)
	switch req.HTTPMethod {
	case "GET":
		return handlers.GetUser(ctx, req, tableName, dynaClient)
	case "POST":
		return handlers.CreateUser(ctx, req, tableName, dynaClient)
	case "PUT":
		return handlers.UpdateUser(ctx, req, tableName, dynaClient)
	case "DELETE":
		return handlers.DeleteUser(ctx, req, tableName, dynaClient)
	default:
		return handlers.UnhandledMethod()
	}
}

package main

import (
	"context"
	"os"
	"strconv"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
)

func handler(ctx context.Context, request events.APIGatewayWebsocketProxyRequest) (events.APIGatewayProxyResponse, error) {
	sess := session.Must(session.NewSession())
	dynamoClient := dynamodb.New(sess)

	connectionID := request.RequestContext.ConnectionID
	username := request.QueryStringParameters["username"]
	if username == "" {
		username = "Anonymous"
	}

	_, err := dynamoClient.PutItem(&dynamodb.PutItemInput{
		TableName: aws.String(os.Getenv("USERS_TABLE")),
		Item: map[string]*dynamodb.AttributeValue{
			"user_id":       {S: aws.String(connectionID)},
			"connection_id": {S: aws.String(connectionID)},
			"username":      {S: aws.String(username)},
			"status":        {S: aws.String("online")},
			"timestamp":     {N: aws.String(strconv.FormatInt(time.Now().Unix(), 10))},
		},
	})

	if err != nil {
		return events.APIGatewayProxyResponse{StatusCode: 500}, err
	}

	return events.APIGatewayProxyResponse{StatusCode: 200}, nil
}

func main() {
	lambda.Start(handler)
}
package main

import (
	"context"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/apigatewaymanagementapi"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/sns"
)

type Message struct {
	Action    string `json:"action"`
	RoomID    string `json:"room_id"`
	Username  string `json:"username"`
	Message   string `json:"message"`
	Timestamp int64  `json:"timestamp"`
}

func handler(ctx context.Context, request events.APIGatewayWebsocketProxyRequest) (events.APIGatewayProxyResponse, error) {
	sess := session.Must(session.NewSession())
	dynamoClient := dynamodb.New(sess)
	snsClient := sns.New(sess)

	var msg Message
	json.Unmarshal([]byte(request.Body), &msg)

	timestamp := time.Now().Unix()
	msg.Timestamp = timestamp

	// Create unique message ID
	messageID := msg.Username + "-" + strconv.FormatInt(timestamp, 10)
	
	// Store message in DynamoDB with deduplication
	_, err := dynamoClient.PutItem(&dynamodb.PutItemInput{
		TableName: aws.String(os.Getenv("MESSAGES_TABLE")),
		Item: map[string]*dynamodb.AttributeValue{
			"room_id":    {S: aws.String(msg.RoomID)},
			"timestamp":  {N: aws.String(strconv.FormatInt(timestamp, 10))},
			"message_id": {S: aws.String(messageID)},
			"username":   {S: aws.String(msg.Username)},
			"message":    {S: aws.String(msg.Message)},
		},
		ConditionExpression: aws.String("attribute_not_exists(message_id)"),
	})

	if err != nil {
		if strings.Contains(err.Error(), "ConditionalCheckFailedException") {
			return events.APIGatewayProxyResponse{StatusCode: 200}, nil
		}
		return events.APIGatewayProxyResponse{StatusCode: 500}, err
	}

	// Get all connected users
	result, err := dynamoClient.Scan(&dynamodb.ScanInput{
		TableName: aws.String(os.Getenv("USERS_TABLE")),
	})

	if err != nil {
		return events.APIGatewayProxyResponse{StatusCode: 500}, err
	}

	// Broadcast message to all connected users except sender
	endpoint := "https://" + request.RequestContext.DomainName + "/" + request.RequestContext.Stage
	apiClient := apigatewaymanagementapi.New(sess, &aws.Config{
		Endpoint: aws.String(endpoint),
	})

	messageData, _ := json.Marshal(msg)
	senderConnectionID := request.RequestContext.ConnectionID

	for _, item := range result.Items {
		connectionID := *item["connection_id"].S
		// Don't send message back to sender
		if connectionID == senderConnectionID {
			continue
		}
		_, err := apiClient.PostToConnection(&apigatewaymanagementapi.PostToConnectionInput{
			ConnectionId: aws.String(connectionID),
			Data:         messageData,
		})
		if err != nil {
			// Remove stale connection
			dynamoClient.DeleteItem(&dynamodb.DeleteItemInput{
				TableName: aws.String(os.Getenv("USERS_TABLE")),
				Key: map[string]*dynamodb.AttributeValue{
					"user_id": {S: aws.String(connectionID)},
				},
			})
		}
	}

	// Send user count update
	userCountMsg := map[string]interface{}{
		"type":      "userCount",
		"count":     len(result.Items),
		"timestamp": timestamp,
	}
	userCountData, _ := json.Marshal(userCountMsg)

	for _, item := range result.Items {
		connectionID := *item["connection_id"].S
		apiClient.PostToConnection(&apigatewaymanagementapi.PostToConnectionInput{
			ConnectionId: aws.String(connectionID),
			Data:         userCountData,
		})
	}

	// Send push notification
	notificationMsg := msg.Username + ": " + msg.Message
	snsClient.Publish(&sns.PublishInput{
		TopicArn: aws.String(os.Getenv("SNS_TOPIC_ARN")),
		Message:  aws.String(notificationMsg),
		Subject:  aws.String("New Chat Message"),
	})

	return events.APIGatewayProxyResponse{StatusCode: 200}, nil
}

func main() {
	lambda.Start(handler)
}
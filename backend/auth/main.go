package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
)

type SignupRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Response struct {
	Message string `json:"message"`
	Token   string `json:"token,omitempty"`
}

func hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

func generateToken(username string) string {
	data := username + "-" + fmt.Sprintf("%d", time.Now().Unix())
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

func handler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	sess := session.Must(session.NewSession())
	dynamoClient := dynamodb.New(sess)

	headers := map[string]string{
		"Access-Control-Allow-Origin":      "*",
		"Access-Control-Allow-Methods":     "GET, POST, PUT, DELETE, OPTIONS",
		"Access-Control-Allow-Headers":     "Content-Type, Authorization, X-Requested-With",
		"Access-Control-Allow-Credentials": "true",
		"Content-Type":                     "application/json",
	}

	// Handle OPTIONS for all paths
	if request.HTTPMethod == "OPTIONS" {
		return events.APIGatewayProxyResponse{
			StatusCode: 200,
			Headers:    headers,
		}, nil
	}

	// Extract path from request
	path := request.Path
	if request.PathParameters != nil && request.PathParameters["proxy"] != "" {
		path = request.PathParameters["proxy"]
	} else {
		// Remove /prod prefix if present
		path = strings.TrimPrefix(path, "/prod")
		path = strings.TrimPrefix(path, "/")
	}

	if path == "signup" && request.HTTPMethod == "POST" {
		return handleSignup(dynamoClient, request.Body, headers)
	}
	
	if path == "login" && request.HTTPMethod == "POST" {
		return handleLogin(dynamoClient, request.Body, headers)
	}

	// Default 404 response
	response := Response{Message: fmt.Sprintf("Path: %s, Method: %s, RawPath: %s not found", path, request.HTTPMethod, request.Path)}
	body, _ := json.Marshal(response)
	return events.APIGatewayProxyResponse{
		StatusCode: 404,
		Headers:    headers,
		Body:       string(body),
	}, nil
}

func handleSignup(dynamoClient *dynamodb.DynamoDB, body string, headers map[string]string) (events.APIGatewayProxyResponse, error) {
	var req SignupRequest
	if err := json.Unmarshal([]byte(body), &req); err != nil {
		response := Response{Message: "Invalid request format"}
		responseBody, _ := json.Marshal(response)
		return events.APIGatewayProxyResponse{
			StatusCode: 400,
			Headers:    headers,
			Body:       string(responseBody),
		}, nil
	}

	if req.Username == "" || req.Email == "" || req.Password == "" {
		response := Response{Message: "All fields are required"}
		responseBody, _ := json.Marshal(response)
		return events.APIGatewayProxyResponse{
			StatusCode: 400,
			Headers:    headers,
			Body:       string(responseBody),
		}, nil
	}

	hashedPassword := hashPassword(req.Password)

	_, err := dynamoClient.PutItem(&dynamodb.PutItemInput{
		TableName: aws.String("chat-auth-users"),
		Item: map[string]*dynamodb.AttributeValue{
			"username":     {S: aws.String(req.Username)},
			"email":        {S: aws.String(req.Email)},
			"password":     {S: aws.String(hashedPassword)},
			"created_at":   {N: aws.String(fmt.Sprintf("%d", time.Now().Unix()))},
		},
		ConditionExpression: aws.String("attribute_not_exists(username)"),
	})

	if err != nil {
		if strings.Contains(err.Error(), "ConditionalCheckFailedException") {
			response := Response{Message: "Username already exists"}
			responseBody, _ := json.Marshal(response)
			return events.APIGatewayProxyResponse{
				StatusCode: 400,
				Headers:    headers,
				Body:       string(responseBody),
			}, nil
		}
		response := Response{Message: "Internal server error"}
		responseBody, _ := json.Marshal(response)
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Headers:    headers,
			Body:       string(responseBody),
		}, nil
	}

	response := Response{Message: "Account created successfully"}
	responseBody, _ := json.Marshal(response)
	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Headers:    headers,
		Body:       string(responseBody),
	}, nil
}

func handleLogin(dynamoClient *dynamodb.DynamoDB, body string, headers map[string]string) (events.APIGatewayProxyResponse, error) {
	var req LoginRequest
	if err := json.Unmarshal([]byte(body), &req); err != nil {
		response := Response{Message: "Invalid request format"}
		responseBody, _ := json.Marshal(response)
		return events.APIGatewayProxyResponse{
			StatusCode: 400,
			Headers:    headers,
			Body:       string(responseBody),
		}, nil
	}

	result, err := dynamoClient.GetItem(&dynamodb.GetItemInput{
		TableName: aws.String("chat-auth-users"),
		Key: map[string]*dynamodb.AttributeValue{
			"username": {S: aws.String(req.Username)},
		},
	})

	if err != nil || result.Item == nil {
		response := Response{Message: "Invalid username or password"}
		responseBody, _ := json.Marshal(response)
		return events.APIGatewayProxyResponse{
			StatusCode: 401,
			Headers:    headers,
			Body:       string(responseBody),
		}, nil
	}

	storedPassword := *result.Item["password"].S
	hashedPassword := hashPassword(req.Password)

	if storedPassword != hashedPassword {
		response := Response{Message: "Invalid username or password"}
		responseBody, _ := json.Marshal(response)
		return events.APIGatewayProxyResponse{
			StatusCode: 401,
			Headers:    headers,
			Body:       string(responseBody),
		}, nil
	}

	token := generateToken(req.Username)
	response := Response{Message: "Login successful", Token: token}
	responseBody, _ := json.Marshal(response)
	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Headers:    headers,
		Body:       string(responseBody),
	}, nil
}

func main() {
	lambda.Start(handler)
}
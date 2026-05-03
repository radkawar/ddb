package dynamodb

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Client is the main struct for performing DynamoDB operations
type Client[T Item] struct {
	// TableName is the name of the DynamoDB table
	TableName string
	// IndexName is the name of the GSI to use for queries (optional)
	IndexName string
	// KeySchema defines the attribute names for hash and sort keys
	KeySchema KeySchema
	// API is the DynamoDB client from AWS SDK
	API *dynamodb.Client
	// Prototype is a zero value of T used for unmarshaling
	Prototype T
}

// Factory methods for creating a new DynamoDB client
func New[T Item](tableName string, opts ...func(*Client[T])) (*Client[T], error) {
	var zero T

	// Validate table name
	if tableName == "" {
		return nil, errors.New("table name cannot be empty")
	}

	client := &Client[T]{
		TableName: tableName,
		KeySchema: DefaultKeySchema(),
	}

	for _, opt := range opts {
		opt(client)
	}

	if client.API == nil {
		cfg, err := config.LoadDefaultConfig(context.Background(),
			config.WithRetryer(func() aws.Retryer {
				return NewLoggingRetryer(3)
			}))
		if err != nil {
			return nil, fmt.Errorf("failed to load AWS config: %w", err)
		}
		client.API = dynamodb.NewFromConfig(cfg)
	}

	return &Client[T]{
		TableName: tableName,
		IndexName: client.IndexName,
		KeySchema: client.KeySchema,
		API:       client.API,
		Prototype: zero,
	}, nil
}

// Must is a helper that panics if the creation of a DynamoDB client fails
func Must[T Item](client *Client[T], err error) *Client[T] {
	if err != nil {
		panic(err)
	}
	return client
}

// EncodeKey converts an Item into a DynamoDB key representation
func (c *Client[T]) EncodeKey(item Item) (map[string]types.AttributeValue, error) {
	hashKey := item.HashKey()
	if hashKey == "" {
		return nil, errors.New("item hash key cannot be empty")
	}

	key := map[string]types.AttributeValue{
		c.KeySchema.HashKeyName: &types.AttributeValueMemberS{Value: hashKey},
	}

	sortKey := item.SortKey()
	if sortKey != "" {
		key[c.KeySchema.SortKeyName] = &types.AttributeValueMemberS{Value: sortKey}
	}

	return key, nil
}

func (c *Client[T]) keyOnly(gen map[string]types.AttributeValue) map[string]types.AttributeValue {
	key := map[string]types.AttributeValue{}
	key[c.KeySchema.HashKeyName] = gen[c.KeySchema.HashKeyName]
	key[c.KeySchema.SortKeyName] = gen[c.KeySchema.SortKeyName]
	return key
}

// EncodeItem converts an Item into a DynamoDB item representation
func (c *Client[T]) EncodeItem(item Item) (map[string]types.AttributeValue, error) {
	attrs, err := MarshalItem(item)
	if err != nil {
		return nil, err
	}

	// Ensure the key attributes are set
	hashKey := item.HashKey()
	if hashKey == "" {
		return nil, errors.New("item hash key cannot be empty")
	}

	attrs[c.KeySchema.HashKeyName] = &types.AttributeValueMemberS{Value: hashKey}

	sortKey := item.SortKey()
	if sortKey != "" {
		attrs[c.KeySchema.SortKeyName] = &types.AttributeValueMemberS{Value: sortKey}
	}

	return attrs, nil
}

// DecodeItem converts a DynamoDB item representation into an Item
func (c *Client[T]) DecodeItem(attrs map[string]types.AttributeValue) (T, error) {
	var item T
	if err := UnmarshalItem(attrs, &item); err != nil {
		return c.Prototype, err
	}
	return item, nil
}

func (c *Client[T]) DecodeItems(attrs []map[string]types.AttributeValue) ([]T, error) {
	items := make([]T, len(attrs))
	for i, attr := range attrs {
		item, err := c.DecodeItem(attr)
		if err != nil {
			return nil, err
		}
		items[i] = item
	}
	return items, nil
}

type OperationsFactory[T Item] struct {
	client *Client[T]
}

func (c *Client[T]) Operations() *OperationsFactory[T] {
	return &OperationsFactory[T]{
		client: c,
	}
}

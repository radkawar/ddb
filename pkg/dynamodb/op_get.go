package dynamodb

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

// NewGetItem creates a new builder for getting an item from DynamoDB.
//
// The key must implement the Item interface with HashKey() and SortKey() methods.
// Only the key fields (hash and sort keys) need to be populated in the provided item.
//
// Example:
//
//	user, err := db.Operations().
//		NewGetItem(User{ID: "user123"}).
//		Execute(ctx)
func (f *OperationsFactory[T]) NewGetItem(key T) *GetItemBuilder[T] {
	return &GetItemBuilder[T]{
		client:         f.client,
		key:            key,
		consistentRead: false,
	}
}

// GetItemBuilder provides a fluent interface for building and executing
// DynamoDB GetItem operations with type safety.
//
// GetItemBuilder is not safe for concurrent use.
type GetItemBuilder[T Item] struct {
	client *Client[T]
	key    T

	// moving inputbuilder logic into this builder
	consistentRead bool
}

// WithConsistentRead configures the read to use strong consistency.
//
// By default, GetItem uses eventually consistent reads. Use this option when
// you need to ensure you're reading the most recent version of the item.
//
// Example:
//
//	user, err := db.Operations().
//		NewGetItem(User{ID: "user123"}).
//		WithConsistentRead(true).
//		Execute(ctx)
func (b *GetItemBuilder[T]) WithConsistentRead(consistent bool) *GetItemBuilder[T] {
	b.consistentRead = consistent
	return b
}

// Execute performs the GetItem operation against DynamoDB.
//
// The operation will:
//   - Marshal the key to DynamoDB attribute values
//   - Execute the get operation
//   - Unmarshal the response into the generic type T
//
// Returns:
//   - The retrieved item and nil error on success
//   - Zero value of T and ErrNotFound if the item doesn't exist
//   - Zero value of T and other errors for operational failures
//
// Example:
//
//	// Simple get
//	user, err := db.Operations().
//		NewGetItem(User{ID: "user123"}).
//		Execute(ctx)
//	if err != nil {
//		if errors.Is(err, dynamodb.ErrNotFound) {
//			// Item doesn't exist
//			return nil, fmt.Errorf("user not found")
//		}
//		return nil, fmt.Errorf("failed to get user: %w", err)
//	}
//
//	// Get with composite key
//	order, err := db.Operations().
//		NewGetItem(Order{
//			CustomerID: "cust123",
//			OrderID:    "order456",
//		}).
//		Execute(ctx)
func (b *GetItemBuilder[T]) Execute(ctx context.Context) (T, error) {
	input, err := b.build()
	if err != nil {
		return b.client.Prototype, err
	}

	result, err := b.client.API.GetItem(ctx, input)
	if err != nil {
		// Return AWS error with context
		return b.client.Prototype, fmt.Errorf("get item %s: %w", formatKey(b.key), err)
	}

	if result.Item == nil {
		// Item not found is a common case that callers handle
		return b.client.Prototype, ErrNotFound
	}

	item, err := b.client.DecodeItem(result.Item)
	if err != nil {
		return b.client.Prototype, fmt.Errorf("decode item: %w", err)
	}

	return item, nil
}

// build constructs the GetItemInput for the AWS SDK.
// This is an internal method that handles the conversion of the builder's state
// into the format required by the AWS SDK.
func (b *GetItemBuilder[T]) build() (*dynamodb.GetItemInput, error) {
	dbKey, err := b.client.EncodeKey(b.key)
	if err != nil {
		return nil, fmt.Errorf("encode key %s: %w", formatKey(b.key), err)
	}

	input := &dynamodb.GetItemInput{
		TableName: aws.String(b.client.TableName),
		Key:       dbKey,
	}

	// Apply consistent read if enabled
	if b.consistentRead {
		input.ConsistentRead = aws.Bool(true)
	}

	return input, nil
}

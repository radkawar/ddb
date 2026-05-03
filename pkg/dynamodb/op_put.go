package dynamodb

import (
	"context"
	"errors"
	"fmt"

	"github.com/radkawar/ddb/pkg/dynamodb/expr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// NewPutItem creates a new builder for putting an item into DynamoDB.
//
// The item must implement the Item interface with HashKey() and SortKey() methods.
// Use the returned builder to add conditions and execute the operation.
//
// Example:
//
//	err := db.Operations().
//		NewPutItem(user).
//		Execute(ctx)
func (f *OperationsFactory[T]) NewPutItem(item T) *PutItemBuilder[T] {
	return &PutItemBuilder[T]{
		client:     f.client,
		item:       item,
		conditions: make([]expr.ConditionExpression, 0),
		ctx:        expr.NewExpressionContext(),
	}
}

// PutItemBuilder provides a fluent interface for building and executing
// DynamoDB PutItem operations with type safety.
//
// PutItemBuilder is not safe for concurrent use.
type PutItemBuilder[T Item] struct {
	client *Client[T]
	item   T

	// moving inputbuilder logic into this builder
	ctx        *expr.ExpressionContext
	conditions []expr.ConditionExpression
}

// WithCondition adds a condition expression that must be satisfied for the put operation to succeed.
// Multiple conditions are combined with AND logic.
//
// Common use cases:
//   - Prevent overwriting existing items: attribute_not_exists(pk)
//   - Optimistic locking: version = :expectedVersion
//   - Conditional updates based on item state
//
// Example - Prevent overwriting existing items:
//
//	pkField := expr.GetField[User, string]("pk")
//	err := db.Operations().
//		NewPutItem(user).
//		WithCondition(pkField.AttributeNotExists()).
//		Execute(ctx)
//
//	if errors.Is(err, dynamodb.ErrConditionalCheckFailed) {
//		// Item already exists
//	}
//
// Example - Optimistic locking with version:
//
//	versionField := expr.GetField[User, int]("version")
//	err := db.Operations().
//		NewPutItem(user).
//		WithCondition(versionField.Eq(user.Version)).
//		Execute(ctx)
//
// Example - Multiple conditions:
//
//	statusField := expr.GetField[User, string]("status")
//	err := db.Operations().
//		NewPutItem(user).
//		WithCondition(pkField.AttributeNotExists()).
//		WithCondition(statusField.Ne("deleted")).
//		Execute(ctx)
func (b *PutItemBuilder[T]) WithCondition(condition expr.ConditionExpression) *PutItemBuilder[T] {
	b.conditions = append(b.conditions, condition)
	return b
}

// Execute performs the PutItem operation against DynamoDB.
//
// The operation will:
//   - Marshal the item to DynamoDB attribute values
//   - Apply any condition expressions
//   - Execute the put operation
//
// Returns:
//   - nil on success
//   - ErrConditionalCheckFailed wrapped with context if a condition fails
//   - Other errors wrapped with operation context
//
// Example:
//
//	user := User{
//		ID:        "user123",
//		Name:      "John Doe",
//		Email:     "john@example.com",
//		CreatedAt: time.Now(),
//	}
//
//	err := db.Operations().
//		NewPutItem(user).
//		Execute(ctx)
//	if err != nil {
//		if errors.Is(err, dynamodb.ErrConditionalCheckFailed) {
//			// Handle conditional check failure
//			return fmt.Errorf("user already exists")
//		}
//		return fmt.Errorf("failed to create user: %w", err)
//	}
func (b *PutItemBuilder[T]) Execute(ctx context.Context) error {
	input, err := b.build()
	if err != nil {
		return err
	}

	// Execute the operation
	_, err = b.client.API.PutItem(ctx, input)
	if err != nil {
		// Check for conditional check failure
		var ccf *types.ConditionalCheckFailedException
		if errors.As(err, &ccf) {
			return fmt.Errorf("put item %s: %w", formatKey(b.item), ErrConditionalCheckFailed)
		}
		// Return AWS error with context
		return fmt.Errorf("put item %s: %w", formatKey(b.item), err)
	}

	return nil
}

// build constructs the PutItemInput for the AWS SDK.
// This is an internal method that handles the conversion of the builder's state
// into the format required by the AWS SDK.
func (b *PutItemBuilder[T]) build() (*dynamodb.PutItemInput, error) {
	// Marshal the item
	dbItem, err := b.client.EncodeItem(b.item)
	if err != nil {
		return nil, fmt.Errorf("encode item: %w", err)
	}

	// Create basic input
	input := &dynamodb.PutItemInput{
		TableName: aws.String(b.client.TableName),
		Item:      dbItem,
	}

	// Add conditions if any
	if len(b.conditions) > 0 {
		condExpr, err := expr.BuildConditionExpression(b.ctx, b.conditions)
		if err != nil {
			return nil, fmt.Errorf("build condition expression: %w", err)
		}

		if condExpr != "" {
			input.ConditionExpression = aws.String(condExpr)
			expr.ApplyExpressionAttributes(b.ctx, input)
		}
	}

	return input, nil
}

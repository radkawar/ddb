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

// NewDeleteItem creates a new builder for deleting an item from DynamoDB.
//
// The key must implement the Item interface with HashKey() and SortKey() methods.
// Only the key fields (hash and sort keys) need to be populated in the provided item.
//
// By default, returns the deleted item's values. Use WithReturnValuesNone to disable.
//
// Example:
//
//	deletedUser, err := db.Operations().
//		NewDeleteItem(User{ID: "user123"}).
//		Execute(ctx)
func (f *OperationsFactory[T]) NewDeleteItem(key T) *DeleteItemBuilder[T] {
	return &DeleteItemBuilder[T]{
		client:          f.client,
		key:             key,
		returnOldValues: true,

		conditions: make([]expr.ConditionExpression, 0),
		ctx:        expr.NewExpressionContext(),
	}
}

// DeleteItemBuilder provides a fluent interface for building and executing
// DynamoDB DeleteItem operations with type safety.
//
// DeleteItemBuilder is not safe for concurrent use.
type DeleteItemBuilder[T Item] struct {
	client *Client[T]
	key    T

	// moving inputbuilder logic into this builder
	returnOldValues bool
	ctx             *expr.ExpressionContext
	conditions      []expr.ConditionExpression
}

// WithCondition adds a condition expression that must be satisfied for the delete to succeed.
// Multiple conditions are combined with AND logic.
//
// Example - Delete only if item exists:
//
//	pkField := expr.GetField[User, string]("pk")
//	deletedUser, err := db.Operations().
//		NewDeleteItem(User{ID: "user123"}).
//		WithCondition(pkField.AttributeExists()).
//		Execute(ctx)
//
// Example - Delete only if status is inactive:
//
//	statusField := expr.GetField[User, string]("status")
//	deletedUser, err := db.Operations().
//		NewDeleteItem(User{ID: "user123"}).
//		WithCondition(statusField.Eq("inactive")).
//		Execute(ctx)
func (b *DeleteItemBuilder[T]) WithCondition(condition expr.ConditionExpression) *DeleteItemBuilder[T] {
	b.conditions = append(b.conditions, condition)
	return b
}

// WithReturnValuesNone configures the operation to not return the deleted item.
//
// By default, DeleteItem returns the item that was deleted. Use this when you
// don't need the deleted values and want to optimize the response size.
//
// Example:
//
//	// Just delete, don't return the item
//	_, err := db.Operations().
//		NewDeleteItem(User{ID: "user123"}).
//		WithReturnValuesNone().
//		Execute(ctx)
func (b *DeleteItemBuilder[T]) WithReturnValuesNone() *DeleteItemBuilder[T] {
	b.returnOldValues = false
	return b
}

// Execute performs the DeleteItem operation against DynamoDB.
//
// The operation will:
//   - Marshal the key to DynamoDB attribute values
//   - Apply any condition expressions
//   - Execute the delete operation
//   - Return the deleted item (unless WithReturnValuesNone was called)
//
// Returns:
//   - The deleted item and nil error on success (if returnOldValues is true)
//   - Zero value of T and ErrNotFound if the item doesn't exist
//   - Zero value of T and ErrConditionalCheckFailed if a condition fails
//   - Zero value of T and other errors for operational failures
//
// Example - Simple delete:
//
//	deletedUser, err := db.Operations().
//		NewDeleteItem(User{ID: "user123"}).
//		Execute(ctx)
//	if err != nil {
//		if errors.Is(err, dynamodb.ErrNotFound) {
//			// Item was already deleted
//			return nil
//		}
//		return fmt.Errorf("failed to delete user: %w", err)
//	}
//	fmt.Printf("Deleted user: %s\n", deletedUser.Name)
//
// Example - Conditional delete with composite key:
//
//	timestampField := expr.GetField[Order, int64]("timestamp")
//	deletedOrder, err := db.Operations().
//		NewDeleteItem(Order{
//			CustomerID: "cust123",
//			OrderID:    "order456",
//		}).
//		WithCondition(timestampField.Lt(time.Now().Add(-30*24*time.Hour).Unix())).
//		Execute(ctx)
func (b *DeleteItemBuilder[T]) Execute(ctx context.Context) (T, error) {
	input, err := b.build()
	if err != nil {
		return b.client.Prototype, err
	}

	// Execute the operation
	result, err := b.client.API.DeleteItem(ctx, input)
	if err != nil {
		// Check for conditional check failure
		var ccf *types.ConditionalCheckFailedException
		if errors.As(err, &ccf) {
			return b.client.Prototype, fmt.Errorf("delete item %s: %w", formatKey(b.key), ErrConditionalCheckFailed)
		}
		// Return AWS error with context
		return b.client.Prototype, fmt.Errorf("delete item %s: %w", formatKey(b.key), err)
	}

	// Handle item not found case
	if result.Attributes == nil {
		return b.client.Prototype, ErrNotFound
	}

	// Decode the deleted item
	item, err := b.client.DecodeItem(result.Attributes)
	if err != nil {
		return b.client.Prototype, fmt.Errorf("decode item: %w", err)
	}

	return item, nil
}

// build constructs the DeleteItemInput for the AWS SDK.
// This is an internal method that handles the conversion of the builder's state
// into the format required by the AWS SDK.
func (b *DeleteItemBuilder[T]) build() (*dynamodb.DeleteItemInput, error) {
	// Convert key to DynamoDB format
	dbKey, err := b.client.EncodeKey(b.key)
	if err != nil {
		return nil, fmt.Errorf("encode key %s: %w", formatKey(b.key), err)
	}

	// Create basic input
	input := &dynamodb.DeleteItemInput{
		TableName:    aws.String(b.client.TableName),
		Key:          dbKey,
		ReturnValues: types.ReturnValueNone,
	}

	if b.returnOldValues {
		input.ReturnValues = types.ReturnValueAllOld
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

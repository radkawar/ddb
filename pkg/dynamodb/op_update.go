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

// NewUpdateItem creates a new builder for updating an item in DynamoDB.
//
// The item must have the key fields (hash and sort keys) populated. Other fields
// are ignored - use WithUpdate to specify which attributes to update.
//
// Example:
//
//	nameField := expr.GetField[User, string]("name")
//	user, err := db.Operations().
//		NewUpdateItem(User{ID: "user123"}).
//		WithUpdate(nameField.Set("Jane Doe")).
//		Execute(ctx)
func (f *OperationsFactory[T]) NewUpdateItem(item T) *UpdateItemBuilder[T] {
	return &UpdateItemBuilder[T]{
		client:          f.client,
		item:            item,
		returnOldValues: false,

		updates:    make([]expr.UpdateExpression, 0),
		conditions: make([]expr.ConditionExpression, 0),
		ctx:        expr.NewExpressionContext(),
	}
}

// UpdateItemBuilder provides a fluent interface for building and executing
// DynamoDB UpdateItem operations with type safety.
//
// UpdateItemBuilder is not safe for concurrent use.
type UpdateItemBuilder[T Item] struct {
	item   T
	client *Client[T]

	// moving inputbuilder logic into this builder
	ctx             *expr.ExpressionContext
	conditions      []expr.ConditionExpression
	updates         []expr.UpdateExpression
	returnOldValues bool
}

// WithCondition adds a condition expression that must be satisfied for the update to succeed.
// Multiple conditions are combined with AND logic.
//
// Example - Optimistic locking:
//
//	versionField := expr.GetField[User, int]("version")
//	user, err := db.Operations().
//		NewUpdateItem(User{ID: "user123"}).
//		WithUpdate(versionField.Set(newVersion)).
//		WithCondition(versionField.Eq(oldVersion)).
//		Execute(ctx)
//
// Example - Update only if item exists:
//
//	pkField := expr.GetField[User, string]("pk")
//	user, err := db.Operations().
//		NewUpdateItem(User{ID: "user123"}).
//		WithUpdate(nameField.Set("New Name")).
//		WithCondition(pkField.AttributeExists()).
//		Execute(ctx)
func (b *UpdateItemBuilder[T]) WithCondition(condition expr.ConditionExpression) *UpdateItemBuilder[T] {
	b.conditions = append(b.conditions, condition)
	return b
}

// WithUpdate adds an update expression to modify item attributes.
//
// Common update operations:
//   - Set: Replace attribute value
//   - Add: Increment numbers or add to sets
//   - Remove: Delete attributes
//   - Append/Prepend: Modify lists
//
// Example - Set multiple attributes:
//
//	nameField := expr.GetField[User, string]("name")
//	emailField := expr.GetField[User, string]("email")
//	updatedAtField := expr.GetField[User, time.Time]("updatedAt")
//
//	user, err := db.Operations().
//		NewUpdateItem(User{ID: "user123"}).
//		WithUpdate(nameField.Set("Jane Doe")).
//		WithUpdate(emailField.Set("jane@example.com")).
//		WithUpdate(updatedAtField.Set(time.Now())).
//		Execute(ctx)
func (b *UpdateItemBuilder[T]) WithUpdate(update expr.UpdateExpression) *UpdateItemBuilder[T] {
	b.updates = append(b.updates, update)
	return b
}

// WithUpdates adds multiple update expressions at once.
//
// Example:
//
//	updates := []expr.UpdateExpression{
//		nameField.Set("Jane Doe"),
//		emailField.Set("jane@example.com"),
//		versionField.Add(1),
//	}
//
//	user, err := db.Operations().
//		NewUpdateItem(User{ID: "user123"}).
//		WithUpdates(updates...).
//		Execute(ctx)
func (b *UpdateItemBuilder[T]) WithUpdates(updates ...expr.UpdateExpression) *UpdateItemBuilder[T] {
	b.updates = append(b.updates, updates...)
	return b
}

// WithReturnOldValues configures the operation to return the item's values
// before the update instead of after.
//
// By default, UpdateItem returns the item with all updates applied.
// Use this when you need to know the previous values.
//
// Example:
//
//	oldUser, err := db.Operations().
//		NewUpdateItem(User{ID: "user123"}).
//		WithUpdate(nameField.Set("Jane Doe")).
//		WithReturnOldValues().
//		Execute(ctx)
//	// oldUser contains the values before the update
func (b *UpdateItemBuilder[T]) WithReturnOldValues() *UpdateItemBuilder[T] {
	b.returnOldValues = true
	return b
}

// Execute performs the UpdateItem operation against DynamoDB.
//
// The operation will:
//   - Build update expressions from the specified updates
//   - Apply any condition expressions
//   - Execute the update operation
//   - Return the item (before or after update based on WithReturnOldValues)
//
// Returns:
//   - The updated item and nil error on success
//   - Zero value of T and ErrConditionalCheckFailed if a condition fails
//   - Zero value of T and other errors for operational failures
//
// Example - Increment a counter:
//
//	viewsField := expr.GetField[Article, int]("views")
//	article, err := db.Operations().
//		NewUpdateItem(Article{ID: "article123"}).
//		WithUpdate(viewsField.Add(1)).
//		Execute(ctx)
//	if err != nil {
//		return fmt.Errorf("failed to increment views: %w", err)
//	}
//	fmt.Printf("Article now has %d views\n", article.Views)
//
// Example - Add tags to a set:
//
//	tagsField := expr.GetStringSetField[Article]("tags")
//	article, err := db.Operations().
//		NewUpdateItem(Article{ID: "article123"}).
//		WithUpdate(tagsField.Add([]string{"golang", "dynamodb"})).
//		Execute(ctx)
func (b *UpdateItemBuilder[T]) Execute(ctx context.Context) (T, error) {
	input, err := b.build()
	if err != nil {
		return b.client.Prototype, err
	}

	// Execute the operation
	result, err := b.client.API.UpdateItem(ctx, input)
	if err != nil {
		// Check for conditional check failure
		var ccf *types.ConditionalCheckFailedException
		if errors.As(err, &ccf) {
			return b.client.Prototype, fmt.Errorf("update item %s: %w", formatKey(b.item), ErrConditionalCheckFailed)
		}
		// Return AWS error with context
		return b.client.Prototype, fmt.Errorf("update item %s: %w", formatKey(b.item), err)
	}

	// Decode the updated item
	item, err := b.client.DecodeItem(result.Attributes)
	if err != nil {
		return b.client.Prototype, fmt.Errorf("decode item: %w", err)
	}

	return item, nil
}

// build constructs the UpdateItemInput for the AWS SDK.
// This is an internal method that handles the conversion of the builder's state
// into the format required by the AWS SDK.
func (b UpdateItemBuilder[T]) build() (*dynamodb.UpdateItemInput, error) {
	// Convert key to DynamoDB format
	gen, err := b.client.EncodeKey(b.item)
	if err != nil {
		return nil, fmt.Errorf("encode key %s: %w", formatKey(b.item), err)
	}

	// Determine return value type
	returnValues := types.ReturnValueAllNew
	if b.returnOldValues {
		returnValues = types.ReturnValueAllOld
	}

	// Create basic input
	input := &dynamodb.UpdateItemInput{
		TableName:    aws.String(b.client.TableName),
		Key:          b.client.keyOnly(gen),
		ReturnValues: returnValues,
	}

	// Process update expressions
	if len(b.updates) > 0 {
		updateExpr, err := expr.BuildUpdateExpression(b.ctx, b.updates)
		if err != nil {
			return nil, fmt.Errorf("build update expression: %w", err)
		}

		if updateExpr != "" {
			input.UpdateExpression = aws.String(updateExpr)
		}
	}

	// Process condition expressions
	if len(b.conditions) > 0 {
		condExpr, err := expr.BuildConditionExpression(b.ctx, b.conditions)
		if err != nil {
			return nil, fmt.Errorf("build condition expression: %w", err)
		}

		if condExpr != "" {
			input.ConditionExpression = aws.String(condExpr)
		}
	}

	// Apply expression attributes
	expr.ApplyExpressionAttributes(b.ctx, input)

	return input, nil
}

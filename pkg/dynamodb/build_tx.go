package dynamodb

import (
	"errors"
	"fmt"

	"github.com/radkawar/ddb/pkg/dynamodb/expr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// TransactOperation defines the type of operation in a transaction
type TransactOperation int

// Define transaction operation types
const (
	_ TransactOperation = iota
	OperationPut
	OperationUpdate
	OperationDelete
	OperationConditionCheck
	OperationGet
)

// TransactWriteItem represents an item to be used in a transaction write operation
type TransactWriteItem[T Item] struct {
	// Operation is the type of operation to perform (Put, Update, Delete, ConditionCheck)
	Operation TransactOperation

	// Item is the item to be used in the operation (required for Put/Update/Delete/ConditionCheck)
	Item T

	// ConditionExpression for the operation (optional)
	ConditionExpression expr.ConditionExpression

	// UpdateExpression to use (for Update operations)
	UpdateExpression expr.UpdateExpression
}

// TransactGetItem represents an item to be retrieved in a transaction get operation
type TransactGetItem[T Item] struct {
	// TableName is the name of the table for this operation (if different from the client's default)
	TableName string

	// Item is the key to be retrieved
	Item T
}

// TransactionInputBuilder helps build transaction operation inputs
type TransactionInputBuilder[T Item] struct {
	client *Client[T]
}

// NewTransactionInputBuilder creates a new transaction input builder
func NewTransactionInputBuilder[T Item](client *Client[T]) *TransactionInputBuilder[T] {
	return &TransactionInputBuilder[T]{
		client: client,
	}
}

// BuildTransactWriteItemsInput builds the input for a TransactWriteItems operation
func (tib *TransactionInputBuilder[T]) BuildTransactWriteItemsInput(items []TransactWriteItem[T], clientToken string) (*dynamodb.TransactWriteItemsInput, error) {
	if len(items) == 0 {
		return nil, errors.New("no transaction write items provided")
	}

	// Convert transactions items to DynamoDB format
	dbItems := make([]types.TransactWriteItem, 0, len(items))
	for _, item := range items {
		result, err := tib.buildTransactWriteItem(item) // Use method on TransactionInputBuilder
		if err != nil {
			return nil, err
		}
		dbItems = append(dbItems, result)
	}

	// Build the input
	input := &dynamodb.TransactWriteItemsInput{
		TransactItems: dbItems,
	}

	// Apply client request token if present
	if clientToken != "" {
		input.ClientRequestToken = aws.String(clientToken)
	}

	return input, nil
}

// BuildTransactGetItemsInput builds the input for a TransactGetItems operation
func (tib *TransactionInputBuilder[T]) BuildTransactGetItemsInput(items []TransactGetItem[T]) (*dynamodb.TransactGetItemsInput, error) {
	if len(items) == 0 {
		return nil, errors.New("no transaction get items provided")
	}

	// Convert the get items to DynamoDB format
	dbItems := make([]types.TransactGetItem, 0, len(items))
	for _, item := range items {
		tableName := tib.client.TableName // Use client from input builder
		if item.TableName != "" {
			tableName = item.TableName
		}

		// Encode the key
		key, err := tib.client.EncodeKey(item.Item)
		if err != nil {
			return nil, fmt.Errorf("encode key for get: %w", err)
		}

		// Add the get item
		getItem := types.TransactGetItem{
			Get: &types.Get{
				TableName: aws.String(tableName),
				Key:       key,
			},
		}
		dbItems = append(dbItems, getItem)
	}

	// Build the input
	input := &dynamodb.TransactGetItemsInput{
		TransactItems: dbItems,
	}

	return input, nil
}

// IsTransactionCancelledException checks if the error is a transaction cancelled exception
func IsTransactionCancelledException(err error) bool {
	var txCancelled *types.TransactionCanceledException
	return errors.As(err, &txCancelled)
}

// GetCancellationReasons extracts the cancellation reasons from a transaction cancelled exception
func GetCancellationReasons(err error) []types.CancellationReason {
	var txCancelled *types.TransactionCanceledException
	if errors.As(err, &txCancelled) {
		return txCancelled.CancellationReasons
	}
	return nil
}

// TransactionErrorWithReasons represents a transaction error with reasons
type TransactionErrorWithReasons struct {
	// Original error
	Err error

	// Cancellation reasons
	Reasons []types.CancellationReason
}

// Error returns the error message
func (e *TransactionErrorWithReasons) Error() string {
	return e.Err.Error()
}

// Unwrap returns the underlying error
func (e *TransactionErrorWithReasons) Unwrap() error {
	return e.Err
}

// GetReasons returns the cancellation reasons
func (e *TransactionErrorWithReasons) GetReasons() []types.CancellationReason {
	return e.Reasons
}

// DefaultTransactionErrorHandler creates a default transaction error handler
func DefaultTransactionErrorHandler(err error) error {
	if err == nil {
		return nil
	}

	var txCancelled *types.TransactionCanceledException
	if errors.As(err, &txCancelled) {
		return &TransactionErrorWithReasons{
			Err:     fmt.Errorf("transaction cancelled: %w", ErrTransactionCancelled),
			Reasons: txCancelled.CancellationReasons,
		}
	}
	return fmt.Errorf("transaction failed: %w", err)
}

// buildTransactWriteItem converts a TransactWriteItem to the AWS SDK type
// Now a method on TransactionInputBuilder
func (tib *TransactionInputBuilder[T]) buildTransactWriteItem(item TransactWriteItem[T]) (types.TransactWriteItem, error) {
	var result types.TransactWriteItem

	switch item.Operation {
	case OperationPut:
		dbItem, err := tib.client.EncodeItem(item.Item)
		if err != nil {
			return result, fmt.Errorf("encode item for put: %w", err)
		}

		put := &types.Put{
			TableName: aws.String(tib.client.TableName),
			Item:      dbItem,
		}

		// Add condition expression if provided
		if item.ConditionExpression != nil {
			ctx := expr.NewExpressionContext()
			expr, err := item.ConditionExpression.ConditionExpression(ctx)
			if err != nil {
				return result, fmt.Errorf("build condition expression: %w", err)
			}

			if expr != "" {
				put.ConditionExpression = aws.String(expr)

				// Only set attribute mappings if they're not empty
				if len(ctx.AttrNames) > 0 {
					put.ExpressionAttributeNames = ctx.AttrNames
				}

				if len(ctx.AttrValues) > 0 {
					put.ExpressionAttributeValues = ctx.AttrValues
				}
			}
		}

		result.Put = put

	case OperationUpdate:
		dbKey, err := tib.client.EncodeKey(item.Item)
		if err != nil {
			return result, fmt.Errorf("encode key for update: %w", err)
		}

		update := &types.Update{
			TableName: aws.String(tib.client.TableName),
			Key:       dbKey,
		}

		// Create a shared context for both update and condition expressions
		ctx := expr.NewExpressionContext()

		// Process update expression
		if item.UpdateExpression != nil {
			updateExpr, err := item.UpdateExpression.UpdateExpression(ctx)
			if err != nil {
				return result, fmt.Errorf("build update expression: %w", err)
			}

			if updateExpr != "" {
				update.UpdateExpression = aws.String(updateExpr)
			}
		}

		// Add condition expression if provided
		if item.ConditionExpression != nil {
			expr, err := item.ConditionExpression.ConditionExpression(ctx)
			if err != nil {
				return result, fmt.Errorf("build condition expression: %w", err)
			}

			if expr != "" {
				update.ConditionExpression = aws.String(expr)
			}
		}

		// Set expression attributes only if they're not empty
		if len(ctx.AttrNames) > 0 {
			update.ExpressionAttributeNames = ctx.AttrNames
		}

		if len(ctx.AttrValues) > 0 {
			update.ExpressionAttributeValues = ctx.AttrValues
		}

		result.Update = update

	case OperationDelete:
		dbKey, err := tib.client.EncodeKey(item.Item)
		if err != nil {
			return result, fmt.Errorf("encode key for delete: %w", err)
		}

		delete := &types.Delete{
			TableName: aws.String(tib.client.TableName),
			Key:       dbKey,
		}

		// Add condition expression if provided
		if item.ConditionExpression != nil {
			ctx := expr.NewExpressionContext()
			expr, err := item.ConditionExpression.ConditionExpression(ctx)
			if err != nil {
				return result, fmt.Errorf("build condition expression: %w", err)
			}

			if expr != "" {
				delete.ConditionExpression = aws.String(expr)

				// Only set attribute mappings if they're not empty
				if len(ctx.AttrNames) > 0 {
					delete.ExpressionAttributeNames = ctx.AttrNames
				}

				if len(ctx.AttrValues) > 0 {
					delete.ExpressionAttributeValues = ctx.AttrValues
				}
			}
		}

		result.Delete = delete

	case OperationConditionCheck:
		dbKey, err := tib.client.EncodeKey(item.Item)
		if err != nil {
			return result, fmt.Errorf("encode key for condition check: %w", err)
		}

		check := &types.ConditionCheck{
			TableName: aws.String(tib.client.TableName),
			Key:       dbKey,
		}

		// ConditionCheck requires a condition expression
		if item.ConditionExpression != nil {
			ctx := expr.NewExpressionContext()
			expr, err := item.ConditionExpression.ConditionExpression(ctx)
			if err != nil {
				return result, fmt.Errorf("build condition expression: %w", err)
			}

			if expr == "" {
				return result, errors.New("condition check requires non-empty condition expression")
			}

			check.ConditionExpression = aws.String(expr)

			// Only set attribute mappings if they're not empty
			if len(ctx.AttrNames) > 0 {
				check.ExpressionAttributeNames = ctx.AttrNames
			}

			if len(ctx.AttrValues) > 0 {
				check.ExpressionAttributeValues = ctx.AttrValues
			}
		} else {
			return result, errors.New("condition check requires a condition expression")
		}

		result.ConditionCheck = check

	default:
		return result, fmt.Errorf("invalid transaction operation type: %v", item.Operation)
	}

	return result, nil
}

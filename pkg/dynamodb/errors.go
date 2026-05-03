package dynamodb

import (
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Sentinel errors for conditions that callers need to handle specifically
var (
	// ErrNotFound is returned when an item is not found
	ErrNotFound = errors.New("dynamodb: item not found")

	// ErrConditionalCheckFailed is returned when a conditional check fails
	ErrConditionalCheckFailed = errors.New("dynamodb: conditional check failed")

	// ErrTransactionCancelled is returned when a transaction is cancelled
	ErrTransactionCancelled = errors.New("dynamodb: transaction cancelled")

	// ErrBatchPartialFailure is returned when a batch operation partially fails
	ErrBatchPartialFailure = errors.New("dynamodb: batch operation partially failed")

	// ErrInvalidCursor is returned when a pagination cursor is invalid
	ErrInvalidCursor = errors.New("dynamodb: invalid cursor")
)

// IsConditionalCheckFailed returns true if the error is a conditional check failure
func IsConditionalCheckFailed(err error) bool {
	if errors.Is(err, ErrConditionalCheckFailed) {
		return true
	}
	var ccf *types.ConditionalCheckFailedException
	return errors.As(err, &ccf)
}

// IsTransactionCancelled returns true if the error is a transaction cancellation
func IsTransactionCancelled(err error) bool {
	if errors.Is(err, ErrTransactionCancelled) {
		return true
	}
	var tce *types.TransactionCanceledException
	return errors.As(err, &tce)
}

// IsNotFound returns true if the error indicates an item was not found
func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound)
}

// formatKey creates a string representation of a DynamoDB key for error messages
func formatKey(item Item) string {
	if item == nil {
		return "<nil>"
	}
	hash := item.HashKey()
	sort := item.SortKey()
	if sort == "" {
		return fmt.Sprintf("{pk=%q}", hash)
	}
	return fmt.Sprintf("{pk=%q, sk=%q}", hash, sort)
}
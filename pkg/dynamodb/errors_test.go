package dynamodb

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// TestSentinelErrors verifies our sentinel errors work correctly
func TestSentinelErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{"NotFound", ErrNotFound},
		{"ConditionalCheckFailed", ErrConditionalCheckFailed},
		{"TransactionCancelled", ErrTransactionCancelled},
		{"BatchPartialFailure", ErrBatchPartialFailure},
		{"InvalidCursor", ErrInvalidCursor},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test that each error is unique
			for _, other := range tests {
				if tt.name != other.name && errors.Is(tt.err, other.err) {
					t.Errorf("%s error should not match %s error", tt.name, other.name)
				}
			}

			// Test that errors.Is works
			if !errors.Is(tt.err, tt.err) {
				t.Errorf("errors.Is should match the same error")
			}
		})
	}
}

// TestIsConditionalCheckFailed tests the helper function
func TestIsConditionalCheckFailed(t *testing.T) {
	t.Run("SentinelError", func(t *testing.T) {
		if !IsConditionalCheckFailed(ErrConditionalCheckFailed) {
			t.Error("IsConditionalCheckFailed should return true for sentinel error")
		}
	})

	t.Run("WrappedError", func(t *testing.T) {
		wrapped := errors.Join(errors.New("wrapper"), ErrConditionalCheckFailed)
		if !IsConditionalCheckFailed(wrapped) {
			t.Error("IsConditionalCheckFailed should return true for wrapped error")
		}
	})

	t.Run("AWSError", func(t *testing.T) {
		awsErr := &types.ConditionalCheckFailedException{
			Message: stringPtr("AWS error"),
		}
		if !IsConditionalCheckFailed(awsErr) {
			t.Error("IsConditionalCheckFailed should return true for AWS error type")
		}
	})

	t.Run("OtherError", func(t *testing.T) {
		if IsConditionalCheckFailed(errors.New("random error")) {
			t.Error("IsConditionalCheckFailed should return false for other errors")
		}
	})
}

// TestIsTransactionCancelled tests the helper function
func TestIsTransactionCancelled(t *testing.T) {
	t.Run("SentinelError", func(t *testing.T) {
		if !IsTransactionCancelled(ErrTransactionCancelled) {
			t.Error("IsTransactionCancelled should return true for sentinel error")
		}
	})

	t.Run("AWSError", func(t *testing.T) {
		awsErr := &types.TransactionCanceledException{
			Message: stringPtr("AWS error"),
		}
		if !IsTransactionCancelled(awsErr) {
			t.Error("IsTransactionCancelled should return true for AWS error type")
		}
	})
}

// TestIsNotFound tests the helper function
func TestIsNotFound(t *testing.T) {
	if !IsNotFound(ErrNotFound) {
		t.Error("IsNotFound should return true for ErrNotFound")
	}

	if IsNotFound(errors.New("other error")) {
		t.Error("IsNotFound should return false for other errors")
	}
}

// TestTransactionErrorWithReasons tests the transaction error type
func TestTransactionErrorWithReasons(t *testing.T) {
	reasons := []types.CancellationReason{
		{
			Item: map[string]types.AttributeValue{
				"id": &types.AttributeValueMemberS{Value: "test-id"},
			},
			Code:    stringPtr("ConditionalCheckFailed"),
			Message: stringPtr("Condition failed"),
		},
	}

	err := &TransactionErrorWithReasons{
		Err:     ErrTransactionCancelled,
		Reasons: reasons,
	}

	t.Run("Error", func(t *testing.T) {
		if err.Error() != ErrTransactionCancelled.Error() {
			t.Errorf("Error() should return underlying error message")
		}
	})

	t.Run("Unwrap", func(t *testing.T) {
		if errors.Unwrap(err) != ErrTransactionCancelled {
			t.Error("Unwrap should return underlying error")
		}
	})

	t.Run("GetReasons", func(t *testing.T) {
		if len(err.GetReasons()) != 1 {
			t.Error("GetReasons should return cancellation reasons")
		}
	})
}

// Helper function
func stringPtr(s string) *string {
	return &s
}
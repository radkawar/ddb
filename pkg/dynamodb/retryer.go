package dynamodb

import (
	"errors"
	"log/slog"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/retry"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// LoggingRetryer is a custom retryer that logs throttling and retry errors
type LoggingRetryer struct {
	*retry.Standard
}

// NewLoggingRetryer creates a new LoggingRetryer with the specified max attempts
func NewLoggingRetryer(maxAttempts int) aws.Retryer {
	return &LoggingRetryer{
		Standard: retry.NewStandard(func(o *retry.StandardOptions) {
			o.MaxAttempts = maxAttempts
		}),
	}
}

// IsErrorRetryable determines if an error should be retried and logs throttling/retry events
func (r *LoggingRetryer) IsErrorRetryable(err error) bool {
	// Check for throttling errors
	var throttlingErr *types.ProvisionedThroughputExceededException
	if errors.As(err, &throttlingErr) {
		slog.Error("ddb throttling detected", "error", err)
		return true
	}

	// Check for other retryable errors
	var retryableErr *types.TransactionInProgressException
	if errors.As(err, &retryableErr) {
		slog.Warn("ddb retryable error detected", "error", err)
		return true
	}

	return r.Standard.IsErrorRetryable(err)
}

// RetryDelay calculates the delay before retrying and logs the delay
func (r *LoggingRetryer) RetryDelay(attempt int, err error) (time.Duration, error) {
	delay, err := r.Standard.RetryDelay(attempt, err)
	if err != nil {
		return 0, err
	}

	slog.Info("ddb retry attempt", "attempt", attempt, "delay", delay)
	return delay, nil
}

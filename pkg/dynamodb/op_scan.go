package dynamodb

import (
	"context"
	"fmt"

	"github.com/radkawar/ddb/pkg/dynamodb/expr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// NewScanItems creates a new builder for scanning items from DynamoDB.
//
// Scan operations examine every item in the table and return all items that
// match the filter criteria. Scans can be expensive and should be used sparingly.
//
// Consider using Query instead when possible, as it's more efficient.
//
// Example:
//
//	// Scan all items
//	items, cursor, err := db.Operations().
//		NewScanItems().
//		Execute(ctx)
//
//	// Scan with filter
//	statusField := expr.GetField[User, string]("status")
//	activeUsers, cursor, err := db.Operations().
//		NewScanItems().
//		WithFilter(statusField.FilterEq("active")).
//		Execute(ctx)
func (f *OperationsFactory[T]) NewScanItems() *ScanItemsBuilder[T] {
	return &ScanItemsBuilder[T]{
		client:         f.client,
		ctx:            expr.NewExpressionContext(),
		filters:        make([]expr.FilterExpression, 0),
		consistentRead: false,
	}
}

// ScanItemsBuilder provides a fluent interface for building and executing
// DynamoDB Scan operations with type safety.
//
// ScanItemsBuilder is not safe for concurrent use.
type ScanItemsBuilder[T Item] struct {
	client *Client[T]

	// moving inputbuilder logic into this builder
	ctx            *expr.ExpressionContext
	filters        []expr.FilterExpression
	limit          *int32
	consistentRead bool
	cursor         *Cursor
	segment        *int32
	totalSegments  *int32
}

// WithLimit sets the maximum number of items to evaluate (not necessarily return).
//
// The scan will stop after examining this many items, before applying any filters.
// If filters are applied, you may receive fewer items than the limit.
//
// Example:
//
//	// Examine at most 100 items
//	items, cursor, err := db.Operations().
//		NewScanItems().
//		WithLimit(100).
//		Execute(ctx)
func (b *ScanItemsBuilder[T]) WithLimit(limit int32) *ScanItemsBuilder[T] {
	b.limit = &limit
	return b
}

// WithConsistentRead configures the scan to use strong consistency.
//
// By default, scans use eventually consistent reads. Use this option when
// you need to ensure you're reading the most recent versions of items.
//
// Note: Consistent reads consume twice the read capacity of eventually consistent reads.
//
// Example:
//
//	items, cursor, err := db.Operations().
//		NewScanItems().
//		WithConsistentRead(true).
//		Execute(ctx)
func (b *ScanItemsBuilder[T]) WithConsistentRead(consistent bool) *ScanItemsBuilder[T] {
	b.consistentRead = consistent
	return b
}

// WithCursor sets the starting point for the scan using a cursor from a previous scan.
//
// Use this for pagination to continue from where a previous scan left off.
//
// Example:
//
//	// First page
//	page1, cursor, err := db.Operations().
//		NewScanItems().
//		WithLimit(100).
//		Execute(ctx)
//
//	// Next page
//	if cursor != nil {
//		page2, nextCursor, err := db.Operations().
//			NewScanItems().
//			WithLimit(100).
//			WithCursor(cursor).
//			Execute(ctx)
//	}
func (b *ScanItemsBuilder[T]) WithCursor(cursor *Cursor) *ScanItemsBuilder[T] {
	b.cursor = cursor
	return b
}

// WithSegment configures the scan to read a specific segment for parallel scanning.
//
// Parallel scans divide the table into multiple segments that can be scanned
// concurrently by different workers. Each worker specifies its segment number
// and the total number of segments.
//
// Parameters:
//   - segment: The zero-based segment number for this scan (0 to totalSegments-1)
//   - totalSegments: The total number of segments (1 to 1,000,000)
//
// Example:
//
//	// Worker 0 of 4 parallel workers
//	items0, cursor0, err := db.Operations().
//		NewScanItems().
//		WithSegment(0, 4).
//		Execute(ctx)
//
//	// Worker 1 of 4 parallel workers
//	items1, cursor1, err := db.Operations().
//		NewScanItems().
//		WithSegment(1, 4).
//		Execute(ctx)
func (b *ScanItemsBuilder[T]) WithSegment(segment, totalSegments int32) *ScanItemsBuilder[T] {
	b.segment = &segment
	b.totalSegments = &totalSegments
	return b
}

// WithFilter adds a filter expression to reduce the items returned.
//
// Important: Filters are applied after items are read, so they don't reduce
// the consumed read capacity. A scan will still examine every item in the table.
//
// Multiple filters are combined with AND logic.
//
// Example - Filter by attribute:
//
//	ageField := expr.GetField[User, int]("age")
//	adults, cursor, err := db.Operations().
//		NewScanItems().
//		WithFilter(ageField.FilterGe(18)).
//		Execute(ctx)
//
// Example - Complex filter:
//
//	statusField := expr.GetField[User, string]("status")
//	verifiedField := expr.GetField[User, bool]("emailVerified")
//
//	users, cursor, err := db.Operations().
//		NewScanItems().
//		WithFilter(
//			expr.FilterAnd(
//				statusField.FilterEq("active"),
//				verifiedField.FilterEq(true),
//			),
//		).
//		Execute(ctx)
func (b *ScanItemsBuilder[T]) WithFilter(filter expr.FilterExpression) *ScanItemsBuilder[T] {
	b.filters = append(b.filters, filter)
	return b
}

// Execute performs the Scan operation against DynamoDB.
//
// The operation will:
//   - Scan the entire table (or from cursor position)
//   - Apply any filter expressions
//   - Return matching items and a cursor for pagination
//
// Returns:
//   - Slice of items matching the filters (or all items if no filters)
//   - Cursor for pagination (nil if no more items)
//   - Error if the operation fails
//
// Example - Scan all items with pagination:
//
//	var allItems []Item
//	var cursor *dynamodb.Cursor
//
//	for {
//		scan := db.Operations().
//			NewScanItems().
//			WithLimit(1000)
//
//		if cursor != nil {
//			scan = scan.WithCursor(cursor)
//		}
//
//		items, nextCursor, err := scan.Execute(ctx)
//		if err != nil {
//			return fmt.Errorf("scan failed: %w", err)
//		}
//
//		allItems = append(allItems, items...)
//
//		if nextCursor == nil {
//			break // Scanned entire table
//		}
//		cursor = nextCursor
//	}
//
// Example - Find items missing an attribute:
//
//	emailField := expr.GetField[User, string]("email")
//	usersWithoutEmail, cursor, err := db.Operations().
//		NewScanItems().
//		WithFilter(emailField.FilterAttributeNotExists()).
//		Execute(ctx)
func (b *ScanItemsBuilder[T]) Execute(ctx context.Context) ([]T, *Cursor, error) {
	input, err := b.build()
	if err != nil {
		return nil, nil, err
	}

	// Execute the operation
	result, err := b.client.API.Scan(ctx, input)
	if err != nil {
		return nil, nil, fmt.Errorf("scan table %s: %w", b.client.TableName, err)
	}

	// Convert results to items
	items := make([]T, len(result.Items))
	for i, item := range result.Items {
		decoded, err := b.client.DecodeItem(item)
		if err != nil {
			return nil, nil, fmt.Errorf("decode item at index %d: %w", i, err)
		}
		items[i] = decoded
	}

	// Handle LastEvaluatedKey if any
	var cursor *Cursor
	if result.LastEvaluatedKey != nil {
		cursor, err = createLastEvaluatedKeyCursor(result.LastEvaluatedKey, b.client.KeySchema)
		if err != nil {
			return items, nil, err
		}
	}

	return items, cursor, nil
}

// build constructs the ScanInput for the AWS SDK.
// This is an internal method that handles the conversion of the builder's state
// into the format required by the AWS SDK.
func (b *ScanItemsBuilder[T]) build() (*dynamodb.ScanInput, error) {
	// Create basic input
	input := &dynamodb.ScanInput{
		TableName: aws.String(b.client.TableName),
	}

	// Apply index name if specified
	if b.client.IndexName != "" {
		input.IndexName = aws.String(b.client.IndexName)
	}

	// Apply options
	if b.limit != nil {
		input.Limit = b.limit
	}

	if b.consistentRead {
		input.ConsistentRead = aws.Bool(true)
	}

	// Apply cursor if provided
	if b.cursor != nil {
		exclusiveStartKey := map[string]types.AttributeValue{
			b.client.KeySchema.HashKeyName: &types.AttributeValueMemberS{Value: b.cursor.HashKey()},
		}

		if b.cursor.SortKey() != "" {
			exclusiveStartKey[b.client.KeySchema.SortKeyName] = &types.AttributeValueMemberS{Value: b.cursor.SortKey()}
		}

		input.ExclusiveStartKey = exclusiveStartKey
	}

	// Apply segment configuration for parallel scanning
	if b.segment != nil && b.totalSegments != nil {
		input.Segment = b.segment
		input.TotalSegments = b.totalSegments
	}

	// Build filter expression if any
	if len(b.filters) > 0 {
		filterExprString, err := expr.BuildFilterExpression(b.ctx, b.filters)
		if err != nil {
			return nil, fmt.Errorf("build filter expression: %w", err)
		}
		if filterExprString != "" {
			input.FilterExpression = aws.String(filterExprString)
		}
	}

	// Apply expression attributes
	expr.ApplyExpressionAttributes(b.ctx, input)

	return input, nil
}

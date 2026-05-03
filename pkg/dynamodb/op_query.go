package dynamodb

import (
	"context"
	"fmt"

	"github.com/radkawar/ddb/pkg/dynamodb/expr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// NewQueryItems creates a new builder for querying items from DynamoDB.
//
// Query operations find items based on primary key values. You must provide
// a key condition expression that includes the partition key.
//
// Example - Query by partition key only:
//
//	hashKey := expr.NewHashKeyField[string]("pk")
//	users, cursor, err := db.Operations().
//		NewQueryItems(hashKey.Eq("USER#active")).
//		Execute(ctx)
//
// Example - Query with partition and sort key:
//
//	hashKey := expr.NewHashKeyField[string]("pk")
//	sortKey := expr.NewSortKeyField[string]("sk")
//	orders, cursor, err := db.Operations().
//		NewQueryItems(
//			expr.And(
//				hashKey.Eq("CUSTOMER#123"),
//				sortKey.BeginsWith("ORDER#"),
//			),
//		).
//		Execute(ctx)
func (f *OperationsFactory[T]) NewQueryItems(keyCondition expr.KeyConditionExpression, opts ...func(*QueryItemsBuilder[T])) *QueryItemsBuilder[T] {
	return &QueryItemsBuilder[T]{
		client:           f.client,
		ctx:              expr.NewExpressionContext(),
		filters:          make([]expr.FilterExpression, 0),
		consistentRead:   false,
		scanIndexForward: true,
		keyCondition:     keyCondition,

		// exploring new pattern for chaining
		result: nil,
		err:    nil,
	}
}

// QueryItemsBuilder provides a fluent interface for building and executing
// DynamoDB Query operations with type safety.
//
// QueryItemsBuilder is not safe for concurrent use.
type QueryItemsBuilder[T Item] struct {
	client *Client[T]

	// moving inputbuilder logic into this builder
	ctx              *expr.ExpressionContext
	filters          []expr.FilterExpression
	keyCondition     expr.KeyConditionExpression
	limit            *int32
	consistentRead   bool
	scanIndexForward bool
	cursor           *Cursor
	result           *dynamodb.QueryOutput
	err              error
}

// WithFilter adds a filter expression to reduce the items returned.
//
// Filters are applied after the query but before results are returned.
// They don't affect the consumed read capacity.
//
// Example - Filter query results:
//
//	statusField := expr.GetField[User, string]("status")
//	activeUsers, cursor, err := db.Operations().
//		NewQueryItems(hashKey.Eq("USER#active")).
//		WithFilter(statusField.FilterEq("active")).
//		Execute(ctx)
//
// Example - Multiple filters (combined with AND):
//
//	ageField := expr.GetField[User, int]("age")
//	countryField := expr.GetField[User, string]("country")
//	users, cursor, err := db.Operations().
//		NewQueryItems(hashKey.Eq("USER#active")).
//		WithFilter(ageField.FilterGt(18)).
//		WithFilter(countryField.FilterEq("US")).
//		Execute(ctx)
func (b *QueryItemsBuilder[T]) WithFilter(filter expr.FilterExpression) *QueryItemsBuilder[T] {
	b.filters = append(b.filters, filter)
	return b
}

// WithLimit sets the maximum number of items to return.
//
// Note: The limit applies before filtering. If you have filters,
// you may receive fewer items than the limit.
//
// Example:
//
//	// Get first 10 orders
//	orders, cursor, err := db.Operations().
//		NewQueryItems(hashKey.Eq("CUSTOMER#123")).
//		WithLimit(10).
//		Execute(ctx)
func (b *QueryItemsBuilder[T]) WithLimit(limit int32) *QueryItemsBuilder[T] {
	b.limit = &limit
	return b
}

// WithConsistentRead configures the query to use strong consistency.
//
// By default, queries use eventually consistent reads. Use this option when
// you need to ensure you're reading the most recent versions of items.
//
// Note: Consistent reads are not supported on global secondary indexes.
//
// Example:
//
//	orders, cursor, err := db.Operations().
//		NewQueryItems(hashKey.Eq("CUSTOMER#123")).
//		WithConsistentRead(true).
//		Execute(ctx)
func (b *QueryItemsBuilder[T]) WithConsistentRead(consistent bool) *QueryItemsBuilder[T] {
	b.consistentRead = consistent
	return b
}

// WithScanIndexBackward configures the query to return items in reverse order.
//
// By default (scanIndexForward=true), results are returned in ascending order
// by sort key. Use this to get items in descending order.
//
// Example - Get most recent orders first:
//
//	// Assuming sort key contains timestamp
//	orders, cursor, err := db.Operations().
//		NewQueryItems(hashKey.Eq("CUSTOMER#123")).
//		WithScanIndexBackward().
//		WithLimit(10).
//		Execute(ctx)
func (b *QueryItemsBuilder[T]) WithScanIndexBackward() *QueryItemsBuilder[T] {
	b.scanIndexForward = false
	return b
}

// WithCursor sets the starting point for the query using a cursor from a previous query.
//
// Use this for pagination to continue from where a previous query left off.
//
// Example:
//
//	// First page
//	page1, cursor, err := db.Operations().
//		NewQueryItems(hashKey.Eq("USER#active")).
//		WithLimit(25).
//		Execute(ctx)
//
//	// Next page
//	if cursor != nil {
//		page2, nextCursor, err := db.Operations().
//			NewQueryItems(hashKey.Eq("USER#active")).
//			WithLimit(25).
//			WithCursor(cursor).
//			Execute(ctx)
//	}
func (b *QueryItemsBuilder[T]) WithCursor(cursor *Cursor) *QueryItemsBuilder[T] {
	b.cursor = cursor
	return b
}

// Execute performs the Query operation against DynamoDB.
//
// The operation will:
//   - Build the key condition expression
//   - Apply any filter expressions
//   - Execute the query
//   - Return matching items and a cursor for pagination
//
// Returns:
//   - Slice of items matching the query
//   - Cursor for pagination (nil if no more items)
//   - Error if the operation fails
//
// Example - Simple query:
//
//	hashKey := expr.NewHashKeyField[string]("pk")
//	users, cursor, err := db.Operations().
//		NewQueryItems(hashKey.Eq("USER#active")).
//		Execute(ctx)
//	if err != nil {
//		return fmt.Errorf("failed to query users: %w", err)
//	}
//
// Example - Query with pagination:
//
//	var allOrders []Order
//	var cursor *dynamodb.Cursor
//
//	for {
//		query := db.Operations().
//			NewQueryItems(hashKey.Eq("CUSTOMER#123")).
//			WithLimit(100)
//
//		if cursor != nil {
//			query = query.WithCursor(cursor)
//		}
//
//		orders, nextCursor, err := query.Execute(ctx)
//		if err != nil {
//			return fmt.Errorf("failed to query orders: %w", err)
//		}
//
//		allOrders = append(allOrders, orders...)
//
//		if nextCursor == nil {
//			break // No more items
//		}
//		cursor = nextCursor
//	}
func (b *QueryItemsBuilder[T]) Execute(ctx context.Context) ([]T, *Cursor, error) {
	result, err := b.ExecuteV2(ctx)
	if err != nil {
		return nil, nil, err
	}

	return DecodeQueryOutput(b.client, result)
}

func (b *QueryItemsBuilder[T]) ExecuteV2(ctx context.Context, opts ...func(*dynamodb.QueryInput)) (*dynamodb.QueryOutput, error) {
	input, err := b.build()
	if err != nil {
		return nil, err
	}

	for _, opt := range opts {
		opt(input)
	}

	return b.client.API.Query(ctx, input)
}

func DecodeQueryOutput[T Item](client *Client[T], result *dynamodb.QueryOutput) ([]T, *Cursor, error) {
	items, err := client.DecodeItems(result.Items)
	if err != nil {
		return nil, nil, err
	}

	// Handle LastEvaluatedKey if any
	var cursor *Cursor
	if result.LastEvaluatedKey != nil {
		cursor, err = createLastEvaluatedKeyCursor(result.LastEvaluatedKey, client.KeySchema)
		if err != nil {
			return items, nil, err
		}
	}

	return items, cursor, nil
}

// build constructs the QueryInput for the AWS SDK.
// This is an internal method that handles the conversion of the builder's state
// into the format required by the AWS SDK.
func (b *QueryItemsBuilder[T]) build() (*dynamodb.QueryInput, error) {
	if b.keyCondition == nil {
		return nil, fmt.Errorf("missing key condition for query")
	}

	keyExpr, err := b.keyCondition.KeyConditionExpression(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("build key condition expression: %w", err)
	}

	// Create basic input
	input := &dynamodb.QueryInput{
		TableName:              aws.String(b.client.TableName),
		KeyConditionExpression: aws.String(keyExpr),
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

	input.ScanIndexForward = aws.Bool(b.scanIndexForward)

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

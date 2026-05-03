package dynamodb

import (
	"context"

	"github.com/radkawar/ddb/pkg/dynamodb/expr"
)

// QueryIterator provides an iterator for paginating through DynamoDB query results.
//
// The iterator lazily fetches pages of results as needed, making it memory-efficient
// for large result sets. It implements the standard Go iterator pattern.
//
// QueryIterator is not safe for concurrent use.
type QueryIterator[T Item] struct {
	client           *Client[T]
	ctx              context.Context
	keyCondition     expr.KeyConditionExpression
	filters          []expr.FilterExpression
	consistentRead   bool
	scanIndexForward bool
	limit            *int32
	cursor           *Cursor
	items            []T
	index            int
	err              error
	exhausted        bool
}

// NewQueryIterator creates a new iterator for querying items from DynamoDB.
//
// The iterator will lazily fetch results in pages as you iterate. Use this
// for memory-efficient processing of large result sets.
//
// Example:
//
//	hashKey := expr.NewHashKeyField[string]("pk")
//	iter := db.NewQueryIterator(ctx, hashKey.Eq("USER#active"))
//
//	for iter.Next() {
//		user := iter.Item()
//		fmt.Printf("User: %s\n", user.Name)
//	}
//
//	if err := iter.Err(); err != nil {
//		return fmt.Errorf("query failed: %w", err)
//	}
func (c *Client[T]) NewQueryIterator(ctx context.Context, key expr.KeyConditionExpression) *QueryIterator[T] {
	return &QueryIterator[T]{
		client:           c,
		ctx:              ctx,
		keyCondition:     key,
		index:            -1,
		scanIndexForward: true, // default
	}
}

// WithFilter adds a filter expression to reduce the items returned.
//
// Filters are applied after the query but before results are returned.
// Multiple calls to WithFilter will combine filters with AND logic.
//
// Example:
//
//	ageField := expr.GetField[User, int]("age")
//	statusField := expr.GetField[User, string]("status")
//
//	iter := db.NewQueryIterator(ctx, hashKey.Eq("USER#active")).
//		WithFilter(ageField.FilterGt(18)).
//		WithFilter(statusField.FilterEq("verified"))
func (qi *QueryIterator[T]) WithFilter(filter expr.FilterExpression) *QueryIterator[T] {
	qi.filters = append(qi.filters, filter)
	return qi
}

// WithConsistentRead configures the iterator to use strong consistency.
//
// By default, queries use eventually consistent reads. Note that consistent
// reads are not supported on global secondary indexes.
//
// Example:
//
//	iter := db.NewQueryIterator(ctx, hashKey.Eq("USER#123")).
//		WithConsistentRead(true)
func (qi *QueryIterator[T]) WithConsistentRead(consistent bool) *QueryIterator[T] {
	qi.consistentRead = consistent
	return qi
}

// WithScanIndexBackward configures the iterator to return items in reverse order.
//
// By default, results are returned in ascending order by sort key.
// Use this to get items in descending order.
//
// Example:
//
//	// Get most recent orders first
//	iter := db.NewQueryIterator(ctx, hashKey.Eq("CUSTOMER#123")).
//		WithScanIndexBackward().
//		WithLimit(10)
func (qi *QueryIterator[T]) WithScanIndexBackward() *QueryIterator[T] {
	qi.scanIndexForward = false
	return qi
}

// WithLimit sets the maximum number of items to evaluate per page.
//
// This controls how many items are fetched in each request to DynamoDB.
// Smaller values mean more requests but less memory usage.
//
// Example:
//
//	// Process items in small batches
//	iter := db.NewQueryIterator(ctx, hashKey.Eq("LOGS#2024")).
//		WithLimit(25)
func (qi *QueryIterator[T]) WithLimit(limit int32) *QueryIterator[T] {
	qi.limit = &limit
	return qi
}

// Next advances the iterator to the next item.
//
// Returns true if there is another item available, false if the iteration
// is complete or an error occurred. Check Err() after iteration completes.
//
// Example:
//
//	iter := db.NewQueryIterator(ctx, hashKey.Eq("USER#active"))
//
//	var users []User
//	for iter.Next() {
//		user := iter.Item()
//		users = append(users, user)
//	}
//
//	if err := iter.Err(); err != nil {
//		return fmt.Errorf("iteration failed: %w", err)
//	}
func (qi *QueryIterator[T]) Next() bool {
	qi.index++

	// If we've exhausted all items and there's no next page, we're done
	if qi.exhausted && qi.index >= len(qi.items) {
		return false
	}

	// If we need to fetch the next page
	if qi.index >= len(qi.items) {
		if err := qi.fetchNextPage(); err != nil {
			qi.err = err
			return false
		}

		// If no items were returned, we're done
		if len(qi.items) == 0 {
			return false
		}

		// Reset index to start of new items
		qi.index = 0
	}

	return qi.index < len(qi.items)
}

// Item returns the current item in the iteration.
//
// Should only be called after Next() returns true. Returns the zero
// value if called inappropriately.
//
// Example:
//
//	for iter.Next() {
//		item := iter.Item()
//		// Process item
//	}
func (qi *QueryIterator[T]) Item() T {
	if qi.index < 0 || qi.index >= len(qi.items) {
		var zero T
		return zero
	}
	return qi.items[qi.index]
}

// Err returns any error that occurred during iteration.
//
// Should be checked after iteration completes (when Next() returns false).
//
// Example:
//
//	for iter.Next() {
//		// Process items
//	}
//
//	if err := iter.Err(); err != nil {
//		return fmt.Errorf("query iteration failed: %w", err)
//	}
func (qi *QueryIterator[T]) Err() error {
	return qi.err
}

// All returns all remaining items as a slice.
//
// This method fetches all remaining pages and returns all items at once.
// For large result sets, consider using Next() instead to process items
// one at a time.
//
// Example:
//
//	iter := db.NewQueryIterator(ctx, hashKey.Eq("PRODUCT#electronics")).
//		WithFilter(priceField.FilterLt(100))
//
//	products, err := iter.All()
//	if err != nil {
//		return fmt.Errorf("failed to get products: %w", err)
//	}
//
//	fmt.Printf("Found %d products under $100\n", len(products))
func (qi *QueryIterator[T]) All() ([]T, error) {
	var result []T

	// Add any remaining items from the current page
	if qi.index >= 0 && qi.index < len(qi.items) {
		result = append(result, qi.items[qi.index:]...)
	}

	// Fetch all remaining pages
	for !qi.exhausted {
		if err := qi.fetchNextPage(); err != nil {
			return result, err
		}
		result = append(result, qi.items...)
	}

	return result, nil
}

// fetchNextPage fetches the next page of items
func (qi *QueryIterator[T]) fetchNextPage() error {
	// Build the query
	builder := qi.client.Operations().NewQueryItems(qi.keyCondition)

	// Apply filters
	for _, filter := range qi.filters {
		builder.WithFilter(filter)
	}

	// Apply options
	builder.WithConsistentRead(qi.consistentRead)
	if !qi.scanIndexForward {
		builder.WithScanIndexBackward()
	}
	if qi.limit != nil {
		builder.WithLimit(*qi.limit)
	}
	if qi.cursor != nil {
		builder.WithCursor(qi.cursor)
	}

	// Execute the query
	items, cursor, err := builder.Execute(qi.ctx)
	if err != nil {
		return err
	}

	// Update state with results
	qi.items = items
	qi.cursor = cursor
	qi.exhausted = cursor == nil

	return nil
}

// ScanIterator provides an iterator for paginating through DynamoDB scan results.
//
// The iterator lazily fetches pages of results as needed, making it memory-efficient
// for large tables. Scans read every item in the table, so use sparingly.
//
// ScanIterator is not safe for concurrent use.
type ScanIterator[T Item] struct {
	client         *Client[T]
	ctx            context.Context
	filters        []expr.FilterExpression
	consistentRead bool
	limit          *int32
	cursor         *Cursor
	items          []T
	index          int
	err            error
	exhausted      bool
}

// NewScanIterator creates a new iterator for scanning the entire table.
//
// Scans read every item in the table and are expensive operations.
// Consider using Query with proper indexes instead when possible.
//
// Example:
//
//	iter := db.NewScanIterator(ctx)
//
//	count := 0
//	for iter.Next() {
//		item := iter.Item()
//		count++
//		// Process item
//	}
//
//	if err := iter.Err(); err != nil {
//		return fmt.Errorf("scan failed: %w", err)
//	}
//
//	fmt.Printf("Total items: %d\n", count)
func (c *Client[T]) NewScanIterator(ctx context.Context) *ScanIterator[T] {
	return &ScanIterator[T]{
		client: c,
		ctx:    ctx,
		index:  -1,
	}
}

// WithFilter adds a filter expression to reduce the items returned.
//
// Important: Filters are applied after items are read, so they don't
// reduce the consumed read capacity. The scan still examines every item.
//
// Example:
//
//	statusField := expr.GetField[User, string]("status")
//	createdField := expr.GetField[User, time.Time]("createdAt")
//	weekAgo := time.Now().Add(-7 * 24 * time.Hour)
//
//	iter := db.NewScanIterator(ctx).
//		WithFilter(
//			expr.FilterAnd(
//				statusField.FilterEq("pending"),
//				createdField.FilterLt(weekAgo),
//			),
//		)
func (si *ScanIterator[T]) WithFilter(filter expr.FilterExpression) *ScanIterator[T] {
	si.filters = append(si.filters, filter)
	return si
}

// WithConsistentRead configures the iterator to use strong consistency.
//
// By default, scans use eventually consistent reads. Consistent reads
// consume twice the read capacity.
//
// Example:
//
//	iter := db.NewScanIterator(ctx).
//		WithConsistentRead(true)
func (si *ScanIterator[T]) WithConsistentRead(consistent bool) *ScanIterator[T] {
	si.consistentRead = consistent
	return si
}

// WithLimit sets the maximum number of items to evaluate per page.
//
// This controls how many items are fetched in each request to DynamoDB.
// For scans, smaller pages can help avoid timeouts on large tables.
//
// Example:
//
//	// Scan in small chunks to avoid timeouts
//	iter := db.NewScanIterator(ctx).
//		WithLimit(100)
func (si *ScanIterator[T]) WithLimit(limit int32) *ScanIterator[T] {
	si.limit = &limit
	return si
}

// Next advances the iterator to the next item.
//
// Returns true if there is another item available, false if the iteration
// is complete or an error occurred. Check Err() after iteration completes.
//
// Example:
//
//	iter := db.NewScanIterator(ctx).
//		WithFilter(activeField.FilterEq(false))
//
//	var inactiveCount int
//	for iter.Next() {
//		inactiveCount++
//	}
//
//	if err := iter.Err(); err != nil {
//		return fmt.Errorf("scan failed: %w", err)
//	}
func (si *ScanIterator[T]) Next() bool {
	si.index++

	// If we've exhausted all items and there's no next page, we're done
	if si.exhausted && si.index >= len(si.items) {
		return false
	}

	// If we need to fetch the next page
	if si.index >= len(si.items) {
		if err := si.fetchNextPage(); err != nil {
			si.err = err
			return false
		}

		// If no items were returned, we're done
		if len(si.items) == 0 {
			return false
		}

		// Reset index to start of new items
		si.index = 0
	}

	return si.index < len(si.items)
}

// Item returns the current item in the iteration.
//
// Should only be called after Next() returns true. Returns the zero
// value if called inappropriately.
//
// Example:
//
//	for iter.Next() {
//		item := iter.Item()
//		// Process item
//	}
func (si *ScanIterator[T]) Item() T {
	if si.index < 0 || si.index >= len(si.items) {
		var zero T
		return zero
	}
	return si.items[si.index]
}

// Err returns any error that occurred during iteration.
//
// Should be checked after iteration completes (when Next() returns false).
//
// Example:
//
//	for iter.Next() {
//		// Process items
//	}
//
//	if err := iter.Err(); err != nil {
//		return fmt.Errorf("scan iteration failed: %w", err)
//	}
func (si *ScanIterator[T]) Err() error {
	return si.err
}

// All returns all remaining items as a slice.
//
// Warning: For large tables, this can consume significant memory.
// Consider using Next() to process items one at a time instead.
//
// Example - Count items with specific attribute:
//
//	emailField := expr.GetField[User, string]("email")
//	iter := db.NewScanIterator(ctx).
//		WithFilter(emailField.FilterAttributeExists())
//
//	usersWithEmail, err := iter.All()
//	if err != nil {
//		return fmt.Errorf("failed to scan users: %w", err)
//	}
//
//	fmt.Printf("%d users have email addresses\n", len(usersWithEmail))
func (si *ScanIterator[T]) All() ([]T, error) {
	var result []T

	// Add any remaining items from the current page
	if si.index >= 0 && si.index < len(si.items) {
		result = append(result, si.items[si.index:]...)
	}

	// Fetch all remaining pages
	for !si.exhausted {
		if err := si.fetchNextPage(); err != nil {
			return result, err
		}
		result = append(result, si.items...)
	}

	return result, nil
}

// fetchNextPage fetches the next page of items
func (si *ScanIterator[T]) fetchNextPage() error {
	// Build the scan
	builder := si.client.Operations().NewScanItems()

	// Apply filters
	for _, filter := range si.filters {
		builder.WithFilter(filter)
	}

	// Apply options
	builder.WithConsistentRead(si.consistentRead)
	if si.limit != nil {
		builder.WithLimit(*si.limit)
	}
	if si.cursor != nil {
		builder.WithCursor(si.cursor)
	}

	// Execute the scan
	items, cursor, err := builder.Execute(si.ctx)
	if err != nil {
		return err
	}

	// Update state with results
	si.items = items
	si.cursor = cursor
	si.exhausted = cursor == nil

	return nil
}

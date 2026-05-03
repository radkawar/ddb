package dynamodb

import (
	"context"
	"fmt"
	"sync"

	"github.com/radkawar/ddb/pkg/dynamodb/expr"
)

// ParallelScanIterator provides concurrent scanning of DynamoDB tables using segments.
//
// Parallel scanning divides a table into multiple segments that can be scanned
// concurrently, significantly improving throughput for large tables.
//
// The iterator manages worker goroutines that scan different segments of the table
// simultaneously and coordinates their results through channels.
//
// ParallelScanIterator is safe for concurrent use by a single consumer.
type ParallelScanIterator[T Item] struct {
	client         *Client[T]
	ctx            context.Context
	filters        []expr.FilterExpression
	consistentRead bool
	limit          *int32
	totalSegments  int32
	
	// Channel for receiving items from workers
	itemsChan      chan T
	errorsChan     chan error
	doneChan       chan struct{}
	
	// Synchronization
	wg             sync.WaitGroup
	once           sync.Once
	
	// Current state
	currentItem    T
	err            error
	started        bool
	closed         bool
	mu             sync.Mutex
}

// NewParallelScanIterator creates a new iterator for parallel scanning.
//
// The totalSegments parameter determines how many concurrent workers will
// scan the table. More segments mean higher throughput but also more
// consumed read capacity.
//
// Recommended segment counts:
//   - Small tables (<1GB): 2-4 segments
//   - Medium tables (1-10GB): 4-8 segments  
//   - Large tables (>10GB): 8-16 segments
//   - Very large tables: up to 1,000,000 segments (DynamoDB maximum)
//
// Example:
//
//	// Scan a large table with 8 parallel workers
//	iter := db.NewParallelScanIterator(ctx, 8)
//	
//	for iter.Next() {
//		item := iter.Item()
//		// Process item
//	}
//	
//	if err := iter.Err(); err != nil {
//		return fmt.Errorf("parallel scan failed: %w", err)
//	}
func (c *Client[T]) NewParallelScanIterator(ctx context.Context, totalSegments int32) *ParallelScanIterator[T] {
	if totalSegments < 1 {
		totalSegments = 1
	}
	if totalSegments > 1000000 {
		totalSegments = 1000000 // DynamoDB maximum
	}
	
	return &ParallelScanIterator[T]{
		client:        c,
		ctx:           ctx,
		totalSegments: totalSegments,
		itemsChan:     make(chan T, totalSegments*100), // Buffer size based on segments
		errorsChan:    make(chan error, totalSegments),
		doneChan:      make(chan struct{}),
	}
}

// WithFilter adds a filter expression to reduce the items returned.
//
// Filters are applied after items are read from each segment.
// Multiple calls to WithFilter will combine filters with AND logic.
//
// Example:
//
//	statusField := expr.GetField[User, string]("status")
//	ageField := expr.GetField[User, int]("age")
//	
//	iter := db.NewParallelScanIterator(ctx, 4).
//		WithFilter(statusField.FilterEq("active")).
//		WithFilter(ageField.FilterGt(18))
func (psi *ParallelScanIterator[T]) WithFilter(filter expr.FilterExpression) *ParallelScanIterator[T] {
	psi.mu.Lock()
	defer psi.mu.Unlock()
	
	if psi.started {
		panic("cannot modify iterator after iteration has started")
	}
	
	psi.filters = append(psi.filters, filter)
	return psi
}

// WithConsistentRead configures the iterator to use strong consistency.
//
// Note that consistent reads consume twice the read capacity and may
// impact performance when using many segments.
//
// Example:
//
//	iter := db.NewParallelScanIterator(ctx, 4).
//		WithConsistentRead(true)
func (psi *ParallelScanIterator[T]) WithConsistentRead(consistent bool) *ParallelScanIterator[T] {
	psi.mu.Lock()
	defer psi.mu.Unlock()
	
	if psi.started {
		panic("cannot modify iterator after iteration has started")
	}
	
	psi.consistentRead = consistent
	return psi
}

// WithLimit sets the maximum number of items each segment should evaluate per request.
//
// This controls the page size for each segment's scan operations.
// Smaller values mean more requests but less memory usage per segment.
//
// Example:
//
//	// Each segment fetches 100 items at a time
//	iter := db.NewParallelScanIterator(ctx, 8).
//		WithLimit(100)
func (psi *ParallelScanIterator[T]) WithLimit(limit int32) *ParallelScanIterator[T] {
	psi.mu.Lock()
	defer psi.mu.Unlock()
	
	if psi.started {
		panic("cannot modify iterator after iteration has started")
	}
	
	psi.limit = &limit
	return psi
}

// Next advances the iterator to the next item.
//
// Returns true if there is another item available, false if the iteration
// is complete or an error occurred. This method blocks until an item is
// available or all segments are exhausted.
//
// The first call to Next() starts the parallel scan workers.
//
// Example:
//
//	iter := db.NewParallelScanIterator(ctx, 4).
//		WithFilter(activeField.FilterEq(true))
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
//	fmt.Printf("Processed %d active items\n", count)
func (psi *ParallelScanIterator[T]) Next() bool {
	// Start workers on first call
	psi.once.Do(func() {
		psi.start()
	})
	
	select {
	case item, ok := <-psi.itemsChan:
		if !ok {
			// Channel closed, iteration complete
			return false
		}
		psi.currentItem = item
		return true
		
	case err := <-psi.errorsChan:
		psi.err = err
		psi.Close()
		return false
		
	case <-psi.ctx.Done():
		psi.err = psi.ctx.Err()
		psi.Close()
		return false
	}
}

// Item returns the current item in the iteration.
//
// Should only be called after Next() returns true.
func (psi *ParallelScanIterator[T]) Item() T {
	return psi.currentItem
}

// Err returns any error that occurred during iteration.
//
// Should be checked after iteration completes (when Next() returns false).
func (psi *ParallelScanIterator[T]) Err() error {
	return psi.err
}

// Close stops all workers and releases resources.
//
// This is called automatically when iteration completes normally or
// encounters an error. It's safe to call multiple times.
func (psi *ParallelScanIterator[T]) Close() error {
	psi.mu.Lock()
	defer psi.mu.Unlock()
	
	if !psi.closed {
		psi.closed = true
		close(psi.doneChan)
		
		// Drain channels to unblock workers
		go func() {
			for range psi.itemsChan {
			}
			for range psi.errorsChan {
			}
		}()
		
		// Wait for all workers to finish
		psi.wg.Wait()
		
		// Close channels
		close(psi.itemsChan)
		close(psi.errorsChan)
	}
	
	return nil
}

// All returns all remaining items as a slice.
//
// This method collects all items from all segments concurrently.
// For very large tables, this can consume significant memory.
//
// Example:
//
//	iter := db.NewParallelScanIterator(ctx, 8).
//		WithFilter(expr.GetField[Item, bool]("archived").FilterEq(true))
//	
//	archivedItems, err := iter.All()
//	if err != nil {
//		return fmt.Errorf("failed to scan archived items: %w", err)
//	}
//	
//	fmt.Printf("Found %d archived items\n", len(archivedItems))
func (psi *ParallelScanIterator[T]) All() ([]T, error) {
	var result []T
	
	for psi.Next() {
		result = append(result, psi.Item())
	}
	
	if err := psi.Err(); err != nil {
		return result, err
	}
	
	return result, nil
}

// start initializes and starts all segment workers
func (psi *ParallelScanIterator[T]) start() {
	psi.mu.Lock()
	defer psi.mu.Unlock()
	
	if psi.started {
		return
	}
	psi.started = true
	
	// Start a worker for each segment
	for segment := int32(0); segment < psi.totalSegments; segment++ {
		psi.wg.Add(1)
		go psi.scanSegment(segment)
	}
	
	// Start a goroutine to close itemsChan when all workers are done
	go func() {
		psi.wg.Wait()
		close(psi.itemsChan)
	}()
}

// scanSegment scans a single segment of the table
func (psi *ParallelScanIterator[T]) scanSegment(segment int32) {
	defer psi.wg.Done()
	
	var cursor *Cursor
	
	for {
		// Check if we should stop
		select {
		case <-psi.doneChan:
			return
		case <-psi.ctx.Done():
			select {
			case psi.errorsChan <- psi.ctx.Err():
			case <-psi.doneChan:
			}
			return
		default:
		}
		
		// Build and execute scan for this segment
		builder := psi.client.Operations().
			NewScanItems().
			WithSegment(segment, psi.totalSegments).
			WithConsistentRead(psi.consistentRead)
		
		// Apply filters
		for _, filter := range psi.filters {
			builder.WithFilter(filter)
		}
		
		// Apply limit if set
		if psi.limit != nil {
			builder.WithLimit(*psi.limit)
		}
		
		// Apply cursor if we have one
		if cursor != nil {
			builder.WithCursor(cursor)
		}
		
		// Execute the scan
		items, nextCursor, err := builder.Execute(psi.ctx)
		if err != nil {
			select {
			case psi.errorsChan <- fmt.Errorf("segment %d scan failed: %w", segment, err):
			case <-psi.doneChan:
			}
			return
		}
		
		// Send items to the channel
		for _, item := range items {
			select {
			case psi.itemsChan <- item:
			case <-psi.doneChan:
				return
			case <-psi.ctx.Done():
				select {
				case psi.errorsChan <- psi.ctx.Err():
				case <-psi.doneChan:
				}
				return
			}
		}
		
		// Check if this segment is exhausted
		if nextCursor == nil {
			return // This segment is done
		}
		
		cursor = nextCursor
	}
}

// ParallelScanResult represents the aggregated results from a parallel scan operation.
type ParallelScanResult[T Item] struct {
	Items         []T
	SegmentErrors map[int32]error
	TotalScanned  int
}

// ParallelScan performs a complete parallel scan and returns all results.
//
// This is a convenience function that creates a ParallelScanIterator,
// collects all results, and handles cleanup automatically.
//
// Example:
//
//	result, err := db.ParallelScan(ctx, 8,
//		expr.GetField[Item, string]("status").FilterEq("pending"))
//	
//	if err != nil {
//		return fmt.Errorf("parallel scan failed: %w", err)
//	}
//	
//	fmt.Printf("Found %d pending items\n", len(result.Items))
func (c *Client[T]) ParallelScan(ctx context.Context, totalSegments int32, filters ...expr.FilterExpression) (*ParallelScanResult[T], error) {
	iter := c.NewParallelScanIterator(ctx, totalSegments)
	
	// Apply filters
	for _, filter := range filters {
		iter.WithFilter(filter)
	}
	
	// Collect all items
	items, err := iter.All()
	if err != nil {
		return nil, err
	}
	
	return &ParallelScanResult[T]{
		Items:        items,
		TotalScanned: len(items),
	}, nil
}
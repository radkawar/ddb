package dynamodb

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// NewBatchGetItems creates a new builder for batch retrieving items from DynamoDB.
//
// BatchGetItem allows you to retrieve up to 100 items in a single request,
// potentially from multiple tables. This is more efficient than multiple
// individual GetItem calls.
//
// Example:
//
//	items, unprocessed, err := db.Operations().
//		NewBatchGetItems().
//		AddKeys([]User{
//			{ID: "user1"},
//			{ID: "user2"},
//			{ID: "user3"},
//		}).
//		Execute(ctx)
func (f *OperationsFactory[T]) NewBatchGetItems() *BatchGetItemsBuilder[T] {
	return &BatchGetItemsBuilder[T]{
		client: f.client,
		keys:   make([]T, 0),
	}
}

// NewBatchPutItems creates a new builder for batch writing items to DynamoDB.
//
// BatchWriteItem allows you to put up to 25 items in a single request.
// This is more efficient than multiple individual PutItem calls.
//
// Note: BatchWriteItem does not support condition expressions.
// If you need conditional puts, use TransactWriteItems instead.
//
// Example:
//
//	unprocessed, err := db.Operations().
//		NewBatchPutItems().
//		AddItems([]User{
//			{ID: "user1", Name: "Alice"},
//			{ID: "user2", Name: "Bob"},
//		}).
//		Execute(ctx)
func (f *OperationsFactory[T]) NewBatchPutItems() *BatchPutItemsBuilder[T] {
	return &BatchPutItemsBuilder[T]{
		client: f.client,
		items:  make([]T, 0),
	}
}

// NewBatchDeleteItems creates a new builder for batch deleting items from DynamoDB.
//
// BatchWriteItem allows you to delete up to 25 items in a single request.
// This is more efficient than multiple individual DeleteItem calls.
//
// Note: BatchWriteItem does not support condition expressions.
// If you need conditional deletes, use TransactWriteItems instead.
//
// Example:
//
//	unprocessed, err := db.Operations().
//		NewBatchDeleteItems().
//		AddKeys([]User{
//			{ID: "user1"},
//			{ID: "user2"},
//		}).
//		Execute(ctx)
func (f *OperationsFactory[T]) NewBatchDeleteItems() *BatchDeleteItemsBuilder[T] {
	return &BatchDeleteItemsBuilder[T]{
		client: f.client,
		keys:   make([]T, 0),
	}
}

// BatchGetItemsBuilder provides a fluent interface for building and executing
// DynamoDB BatchGetItem operations with type safety.
//
// BatchGetItemsBuilder is not safe for concurrent use.
type BatchGetItemsBuilder[T Item] struct {
	client *Client[T]
	keys   []T

	// moving inputbuilder logic into this builder
	consistentRead bool
}

// AddKey adds a single key to retrieve in the batch operation.
//
// Only the key fields (hash and sort keys) need to be populated in the provided item.
//
// Example:
//
//	items, unprocessed, err := db.Operations().
//		NewBatchGetItems().
//		AddKey(User{ID: "user1"}).
//		AddKey(User{ID: "user2"}).
//		Execute(ctx)
func (b *BatchGetItemsBuilder[T]) AddKey(key T) *BatchGetItemsBuilder[T] {
	b.keys = append(b.keys, key)
	return b
}

// AddKeys adds multiple keys to retrieve in the batch operation.
//
// This is more convenient than calling AddKey multiple times.
//
// Example:
//
//	keysToGet := []User{
//		{ID: "user1"},
//		{ID: "user2"},
//		{ID: "user3"},
//	}
//	items, unprocessed, err := db.Operations().
//		NewBatchGetItems().
//		AddKeys(keysToGet).
//		Execute(ctx)
func (b *BatchGetItemsBuilder[T]) AddKeys(keys []T) *BatchGetItemsBuilder[T] {
	b.keys = append(b.keys, keys...)
	return b
}

// WithConsistentRead configures the batch get to use strong consistency.
//
// By default, batch gets use eventually consistent reads. Use this option when
// you need to ensure you're reading the most recent versions of items.
//
// Note: Consistent reads consume twice the read capacity of eventually consistent reads.
//
// Example:
//
//	items, unprocessed, err := db.Operations().
//		NewBatchGetItems().
//		AddKeys(keys).
//		WithConsistentRead(true).
//		Execute(ctx)
func (b *BatchGetItemsBuilder[T]) WithConsistentRead(consistent bool) *BatchGetItemsBuilder[T] {
	b.consistentRead = consistent
	return b
}

// Execute performs the BatchGetItem operation against DynamoDB.
//
// The operation will:
//   - Validate the batch size (max 100 items)
//   - Retrieve all requested items in a single request
//   - Return both successful items and any unprocessed keys
//
// Returns:
//   - items: Successfully retrieved items
//   - unprocessed: Keys that couldn't be processed (retry these)
//   - error: ErrBatchPartialFailure if some keys weren't processed, or other errors
//
// Example - Simple batch get:
//
//	items, unprocessed, err := db.Operations().
//		NewBatchGetItems().
//		AddKeys(keysToGet).
//		Execute(ctx)
//	if err != nil {
//		if errors.Is(err, dynamodb.ErrBatchPartialFailure) {
//			// Some items weren't processed - retry unprocessed keys
//			fmt.Printf("Retrieved %d items, %d unprocessed\n", len(items), len(unprocessed))
//		} else {
//			return fmt.Errorf("batch get failed: %w", err)
//		}
//	}
//
// Example - Retry unprocessed keys:
//
//	var allItems []User
//	keysToProcess := initialKeys
//
//	for len(keysToProcess) > 0 {
//		items, unprocessed, err := db.Operations().
//			NewBatchGetItems().
//			AddKeys(keysToProcess).
//			Execute(ctx)
//
//		allItems = append(allItems, items...)
//
//		if err != nil && !errors.Is(err, dynamodb.ErrBatchPartialFailure) {
//			return fmt.Errorf("batch get failed: %w", err)
//		}
//
//		keysToProcess = unprocessed
//		if len(unprocessed) > 0 {
//			time.Sleep(100 * time.Millisecond) // Back off before retry
//		}
//	}
func (b *BatchGetItemsBuilder[T]) Execute(ctx context.Context) ([]T, []T, error) {
	input, err := b.build()
	if err != nil {
		return nil, nil, err
	}

	// Execute batch get using the client from the builder
	result, err := b.client.API.BatchGetItem(ctx, input)
	if err != nil {
		return nil, b.keys, fmt.Errorf("batch get items from table %s: %w", b.client.TableName, err)
	}

	// Process successfully retrieved items
	items := make([]T, 0)
	tableResponses, exists := result.Responses[b.client.TableName]
	if exists && len(tableResponses) > 0 {
		items = make([]T, len(tableResponses))
		for i, itemAttrs := range tableResponses {
			decoded, decodeErr := b.client.DecodeItem(itemAttrs)
			if decodeErr != nil {
				return items[:i], nil, fmt.Errorf("decode item at index %d: %w", i, decodeErr)
			}
			items[i] = decoded
		}
	}

	// Process UnprocessedKeys
	unprocessedKeys := make([]T, 0)
	unprocessedKeyAttrs, unprocessedExists := result.UnprocessedKeys[b.client.TableName]
	if unprocessedExists && len(unprocessedKeyAttrs.Keys) > 0 {
		unprocessedKeys = make([]T, len(unprocessedKeyAttrs.Keys))
		for i, keyAttrs := range unprocessedKeyAttrs.Keys {
			// decodeItem can decode key attributes as well
			decodedKey, decodeErr := b.client.DecodeItem(keyAttrs)
			if decodeErr != nil {
				return items, unprocessedKeys[:i], fmt.Errorf("decode unprocessed key at index %d: %w", i, decodeErr)
			}
			unprocessedKeys[i] = decodedKey
		}
	}

	// Return partial failure error if we have unprocessed keys
	if len(unprocessedKeys) > 0 {
		return items, unprocessedKeys, ErrBatchPartialFailure
	}

	return items, unprocessedKeys, nil
}

// build constructs the BatchGetItemInput
func (b *BatchGetItemsBuilder[T]) build() (*dynamodb.BatchGetItemInput, error) {
	// Validate batch size
	if len(b.keys) == 0 {
		return nil, errors.New("batch get items: empty keys provided")
	}
	if len(b.keys) > 100 {
		return nil, fmt.Errorf("batch get items: exceeded limit of 100 keys, got %d", len(b.keys))
	}

	// Convert keys to DynamoDB format
	keyAttrs := make([]map[string]types.AttributeValue, len(b.keys))
	for i, key := range b.keys {
		dbKey, err := b.client.EncodeKey(key)
		if err != nil {
			return nil, fmt.Errorf("encode key at index %d: %w", i, err)
		}
		keyAttrs[i] = dbKey
	}

	// Set up batch get input
	input := &dynamodb.BatchGetItemInput{
		RequestItems: map[string]types.KeysAndAttributes{
			b.client.TableName: {
				Keys:           keyAttrs,
				ConsistentRead: aws.Bool(b.consistentRead),
			},
		},
	}

	return input, nil
}

// BatchPutItemsBuilder provides a fluent interface for building and executing
// DynamoDB BatchWriteItem put operations with type safety.
//
// BatchPutItemsBuilder is not safe for concurrent use.
type BatchPutItemsBuilder[T Item] struct {
	client *Client[T]
	items  []T
}

// AddItem adds a single item to write in the batch operation.
//
// The entire item will be written, replacing any existing item with the same key.
//
// Example:
//
//	unprocessed, err := db.Operations().
//		NewBatchPutItems().
//		AddItem(User{ID: "user1", Name: "Alice", Age: 30}).
//		AddItem(User{ID: "user2", Name: "Bob", Age: 25}).
//		Execute(ctx)
func (b *BatchPutItemsBuilder[T]) AddItem(item T) *BatchPutItemsBuilder[T] {
	b.items = append(b.items, item)
	return b
}

// AddItems adds multiple items to write in the batch operation.
//
// This is more convenient than calling AddItem multiple times.
//
// Example:
//
//	users := []User{
//		{ID: "user1", Name: "Alice", Age: 30},
//		{ID: "user2", Name: "Bob", Age: 25},
//		{ID: "user3", Name: "Charlie", Age: 35},
//	}
//	unprocessed, err := db.Operations().
//		NewBatchPutItems().
//		AddItems(users).
//		Execute(ctx)
func (b *BatchPutItemsBuilder[T]) AddItems(items []T) *BatchPutItemsBuilder[T] {
	b.items = append(b.items, items...)
	return b
}

// Execute performs the BatchWriteItem operation for puts against DynamoDB.
//
// The operation will:
//   - Validate the batch size (max 25 items)
//   - Write all items in a single request
//   - Return any unprocessed items that need to be retried
//
// Returns:
//   - unprocessed: Items that couldn't be processed (retry these)
//   - error: ErrBatchPartialFailure if some items weren't processed, or other errors
//
// Example - Batch put with retry:
//
//	itemsToWrite := generateUsers(100) // More than 25 items
//
//	// Process in chunks of 25
//	for i := 0; i < len(itemsToWrite); i += 25 {
//		end := i + 25
//		if end > len(itemsToWrite) {
//			end = len(itemsToWrite)
//		}
//
//		chunk := itemsToWrite[i:end]
//		for len(chunk) > 0 {
//			unprocessed, err := db.Operations().
//				NewBatchPutItems().
//				AddItems(chunk).
//				Execute(ctx)
//
//			if err != nil && !errors.Is(err, dynamodb.ErrBatchPartialFailure) {
//				return fmt.Errorf("batch put failed: %w", err)
//			}
//
//			chunk = unprocessed
//			if len(unprocessed) > 0 {
//				time.Sleep(100 * time.Millisecond) // Back off
//			}
//		}
//	}
func (b *BatchPutItemsBuilder[T]) Execute(ctx context.Context) ([]T, error) {
	input, err := b.build()
	if err != nil {
		return nil, err
	}

	// Execute batch write
	result, err := b.client.API.BatchWriteItem(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("batch write items to table %s: %w", b.client.TableName, err)
	}

	// Process response for unprocessed items
	// Check for unprocessed items
	unprocessed, exists := result.UnprocessedItems[b.client.TableName]
	if !exists || len(unprocessed) == 0 {
		return []T{}, nil // Success, no unprocessed items
	}

	// Process unprocessed items
	failedItems := make([]T, 0, len(unprocessed))
	for _, req := range unprocessed {
		if req.PutRequest != nil && req.PutRequest.Item != nil {
			failedItem, decodeErr := b.client.DecodeItem(req.PutRequest.Item)
			if decodeErr != nil {
				// Log or collect decode errors? For now, add to a general batch error.
				continue // Skip item that couldn't be decoded
			}
			failedItems = append(failedItems, failedItem)
		}
	}

	if len(failedItems) > 0 {
		return failedItems, ErrBatchPartialFailure
	}

	// If unprocessed items existed but none could be decoded/matched, return partial error
	return []T{}, ErrBatchPartialFailure
}

// build constructs the BatchWriteItemInput for put operations
func (b *BatchPutItemsBuilder[T]) build() (*dynamodb.BatchWriteItemInput, error) {
	// Validate batch size
	if len(b.items) == 0 {
		return nil, errors.New("batch put items: empty items provided")
	}
	if len(b.items) > 25 {
		return nil, fmt.Errorf("batch put items: exceeded limit of 25 items, got %d", len(b.items))
	}

	// Build write requests
	requests := make([]types.WriteRequest, len(b.items))
	for i, item := range b.items {
		// For puts, encode the entire item
		dbItem, err := b.client.EncodeItem(item)
		if err != nil {
			return nil, fmt.Errorf("encode item at index %d: %w", i, err)
		}
		requests[i] = types.WriteRequest{
			PutRequest: &types.PutRequest{
				Item: dbItem,
			},
		}
	}

	// Set up batch write input
	input := &dynamodb.BatchWriteItemInput{
		RequestItems: map[string][]types.WriteRequest{
			b.client.TableName: requests,
		},
	}

	return input, nil
}

// BatchDeleteItemsBuilder provides a fluent interface for building and executing
// DynamoDB BatchWriteItem delete operations with type safety.
//
// BatchDeleteItemsBuilder is not safe for concurrent use.
type BatchDeleteItemsBuilder[T Item] struct {
	client *Client[T]
	keys   []T
}

// AddKey adds a single key to delete in the batch operation.
//
// Only the key fields (hash and sort keys) need to be populated in the provided item.
//
// Example:
//
//	unprocessed, err := db.Operations().
//		NewBatchDeleteItems().
//		AddKey(User{ID: "user1"}).
//		AddKey(User{ID: "user2"}).
//		Execute(ctx)
func (b *BatchDeleteItemsBuilder[T]) AddKey(key T) *BatchDeleteItemsBuilder[T] {
	b.keys = append(b.keys, key)
	return b
}

// AddKeys adds multiple keys to delete in the batch operation.
//
// This is more convenient than calling AddKey multiple times.
//
// Example:
//
//	keysToDelete := []User{
//		{ID: "user1"},
//		{ID: "user2"},
//		{ID: "user3"},
//	}
//	unprocessed, err := db.Operations().
//		NewBatchDeleteItems().
//		AddKeys(keysToDelete).
//		Execute(ctx)
func (b *BatchDeleteItemsBuilder[T]) AddKeys(keys []T) *BatchDeleteItemsBuilder[T] {
	b.keys = append(b.keys, keys...)
	return b
}

// Execute performs the BatchWriteItem operation for deletes against DynamoDB.
//
// The operation will:
//   - Validate the batch size (max 25 items)
//   - Delete all items in a single request
//   - Return any unprocessed items that need to be retried
//
// Returns:
//   - unprocessed: Keys that couldn't be processed (retry these)
//   - error: ErrBatchPartialFailure if some items weren't processed, or other errors
//
// Example - Batch delete with error handling:
//
//	keysToDelete := getInactiveUserKeys() // Get keys to delete
//
//	for len(keysToDelete) > 0 {
//		// Take up to 25 keys
//		batchSize := 25
//		if len(keysToDelete) < batchSize {
//			batchSize = len(keysToDelete)
//		}
//
//		batch := keysToDelete[:batchSize]
//		keysToDelete = keysToDelete[batchSize:]
//
//		unprocessed, err := db.Operations().
//			NewBatchDeleteItems().
//			AddKeys(batch).
//			Execute(ctx)
//
//		if err != nil {
//			if errors.Is(err, dynamodb.ErrBatchPartialFailure) {
//				// Add unprocessed back to the queue
//				keysToDelete = append(unprocessed, keysToDelete...)
//				time.Sleep(100 * time.Millisecond)
//			} else {
//				return fmt.Errorf("batch delete failed: %w", err)
//			}
//		}
//	}
func (b *BatchDeleteItemsBuilder[T]) Execute(ctx context.Context) ([]T, error) {
	input, err := b.build()
	if err != nil {
		return nil, err
	}

	// Execute batch write
	result, err := b.client.API.BatchWriteItem(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("batch write items to table %s: %w", b.client.TableName, err)
	}

	// Process response for unprocessed items
	unprocessed, exists := result.UnprocessedItems[b.client.TableName]
	if !exists || len(unprocessed) == 0 {
		return []T{}, nil // Success, no unprocessed items
	}

	// Process unprocessed items
	failedItems := make([]T, 0, len(unprocessed))
	for _, req := range unprocessed {
		if req.DeleteRequest != nil && req.DeleteRequest.Key != nil {
			failedItem, decodeErr := b.client.DecodeItem(req.DeleteRequest.Key)
			if decodeErr != nil {
				// Log or collect decode errors? For now, add to a general batch error.
				continue // Skip key that couldn't be decoded
			}
			failedItems = append(failedItems, failedItem)
		}
	}

	if len(failedItems) > 0 {
		return failedItems, ErrBatchPartialFailure
	}

	// If unprocessed items existed but none could be decoded/matched, return partial error
	return []T{}, ErrBatchPartialFailure
}

// build constructs the BatchWriteItemInput for delete operations
func (b *BatchDeleteItemsBuilder[T]) build() (*dynamodb.BatchWriteItemInput, error) {
	// Validate batch size
	if len(b.keys) == 0 {
		return nil, errors.New("batch delete items: empty keys provided")
	}
	if len(b.keys) > 25 {
		return nil, fmt.Errorf("batch delete items: exceeded limit of 25 keys, got %d", len(b.keys))
	}

	// Build write requests
	requests := make([]types.WriteRequest, len(b.keys))
	for i, key := range b.keys {
		// For deletes, encode just the key
		dbKey, err := b.client.EncodeKey(key)
		if err != nil {
			return nil, fmt.Errorf("encode key at index %d: %w", i, err)
		}
		requests[i] = types.WriteRequest{
			DeleteRequest: &types.DeleteRequest{
				Key: dbKey,
			},
		}
	}

	// Set up batch write input
	input := &dynamodb.BatchWriteItemInput{
		RequestItems: map[string][]types.WriteRequest{
			b.client.TableName: requests,
		},
	}

	return input, nil
}

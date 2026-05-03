package dynamodb

import (
	"context"
	"errors"
	"fmt"

	"github.com/radkawar/ddb/pkg/dynamodb/expr"
)

// Transactions returns a factory for creating DynamoDB transaction operations.
//
// Transactions provide ACID guarantees for operations across multiple items,
// even across tables. Use transactions when you need to ensure multiple
// operations succeed or fail together.
//
// Example:
//
//	err := db.Transactions().
//		NewWriteTransaction().
//		AddPut(newUser, nil).
//		AddUpdate(account, balanceField.Add(-100), balanceField.Gte(100)).
//		ExecuteWrite(ctx)
func (c *Client[T]) Transactions() *TransactionFactory[T] {
	return &TransactionFactory[T]{
		client: c,
	}
}

// TransactionFactory provides methods for creating transaction builders.
type TransactionFactory[T Item] struct {
	client *Client[T]
}

// NewWriteTransaction creates a builder for transactional write operations.
//
// Write transactions can include up to 100 actions across Put, Update,
// Delete, and ConditionCheck operations. All operations must succeed
// or the entire transaction is rolled back.
//
// Example:
//
//	err := db.Transactions().
//		NewWriteTransaction().
//		AddPut(order, nil).
//		AddUpdate(inventory, quantityField.Add(-1), quantityField.Gt(0)).
//		AddConditionCheck(customer, statusField.Eq("active")).
//		ExecuteWrite(ctx)
func (f *TransactionFactory[T]) NewWriteTransaction() *TransactionBuilder[T] {
	return NewTransactionBuilder(f.client).
		WithErrorHandler(DefaultTransactionErrorHandler)
}

// NewGetTransaction creates a builder for transactional read operations.
//
// Get transactions can include up to 100 Get operations. The reads are
// performed with strong consistency as part of the transaction.
//
// Example:
//
//	items, err := db.Transactions().
//		NewGetTransaction().
//		AddGet(User{ID: "user1"}, "users-table").
//		AddGet(Account{ID: "acc1"}, "accounts-table").
//		ExecuteGet(ctx)
func (f *TransactionFactory[T]) NewGetTransaction() *TransactionBuilder[T] {
	return NewTransactionBuilder(f.client).
		WithErrorHandler(DefaultTransactionErrorHandler)
}

// TransactionBuilder provides a fluent interface for building and executing
// DynamoDB transaction operations with type safety.
//
// TransactionBuilder is not safe for concurrent use.
type TransactionBuilder[T Item] struct {
	client       *Client[T]
	writeItems   []TransactWriteItem[T]
	getItems     []TransactGetItem[T]
	clientToken  string
	errorHandler func(error) error
}

// NewTransactionBuilder creates a new transaction builder.
// This is typically called internally by the TransactionFactory methods.
func NewTransactionBuilder[T Item](client *Client[T]) *TransactionBuilder[T] {
	return &TransactionBuilder[T]{
		client:       client,
		writeItems:   []TransactWriteItem[T]{},
		getItems:     []TransactGetItem[T]{},
		errorHandler: DefaultTransactionErrorHandler, // Use the default handler from build_tx
	}
}

// WithClientRequestToken sets a client request token for idempotency.
//
// If a transaction is interrupted, you can retry with the same token
// to ensure the transaction is only applied once.
//
// Example:
//
//	token := uuid.New().String()
//	err := db.Transactions().
//		NewWriteTransaction().
//		WithClientRequestToken(token).
//		AddPut(order, nil).
//		ExecuteWrite(ctx)
func (tb *TransactionBuilder[T]) WithClientRequestToken(token string) *TransactionBuilder[T] {
	tb.clientToken = token
	return tb
}

// WithErrorHandler sets a custom error handler for transaction errors.
//
// The error handler can inspect and wrap transaction-specific errors.
// By default, uses DefaultTransactionErrorHandler which wraps
// TransactionCanceledException with ErrTransactionCancelled.
//
// Example:
//
//	customHandler := func(err error) error {
//		var txErr *types.TransactionCanceledException
//		if errors.As(err, &txErr) {
//			// Log cancellation reasons
//			for _, reason := range txErr.CancellationReasons {
//				log.Printf("Transaction cancelled: %s", reason.Message)
//			}
//		}
//		return err
//	}
//
//	err := db.Transactions().
//		NewWriteTransaction().
//		WithErrorHandler(customHandler).
//		AddPut(item, nil).
//		ExecuteWrite(ctx)
func (tb *TransactionBuilder[T]) WithErrorHandler(handler func(error) error) *TransactionBuilder[T] {
	tb.errorHandler = handler
	return tb
}

// AddPut adds a Put operation to the write transaction.
//
// The item will be created or completely replaced. An optional condition
// expression can be provided to make the put conditional.
//
// Example - Simple put:
//
//	err := db.Transactions().
//		NewWriteTransaction().
//		AddPut(User{ID: "user1", Name: "Alice"}, nil).
//		ExecuteWrite(ctx)
//
// Example - Conditional put (only if item doesn't exist):
//
//	pkField := expr.GetField[User, string]("pk")
//	err := db.Transactions().
//		NewWriteTransaction().
//		AddPut(user, pkField.AttributeNotExists()).
//		ExecuteWrite(ctx)
func (tb *TransactionBuilder[T]) AddPut(item T, condition expr.ConditionExpression) *TransactionBuilder[T] {
	tb.writeItems = append(tb.writeItems, TransactWriteItem[T]{
		Operation:           OperationPut,
		Item:                item,
		ConditionExpression: condition,
	})
	return tb
}

// AddUpdate adds an Update operation to the write transaction.
//
// Only the key fields need to be populated in the item. The update expression
// specifies which attributes to modify. An optional condition can be provided.
//
// Example - Transfer money between accounts:
//
//	balanceField := expr.GetField[Account, int]("balance")
//
//	err := db.Transactions().
//		NewWriteTransaction().
//		AddUpdate(
//			Account{ID: "acc1"},
//			balanceField.Add(-100),
//			balanceField.Gte(100), // Ensure sufficient balance
//		).
//		AddUpdate(
//			Account{ID: "acc2"},
//			balanceField.Add(100),
//			nil,
//		).
//		ExecuteWrite(ctx)
func (tb *TransactionBuilder[T]) AddUpdate(item T, update expr.UpdateExpression, condition expr.ConditionExpression) *TransactionBuilder[T] {
	tb.writeItems = append(tb.writeItems, TransactWriteItem[T]{
		Operation:           OperationUpdate,
		Item:                item,
		UpdateExpression:    update,
		ConditionExpression: condition,
	})
	return tb
}

// AddDelete adds a Delete operation to the write transaction.
//
// Only the key fields need to be populated in the item. An optional
// condition expression can be provided to make the delete conditional.
//
// Example - Delete with condition:
//
//	statusField := expr.GetField[Order, string]("status")
//	err := db.Transactions().
//		NewWriteTransaction().
//		AddDelete(
//			Order{ID: "order123"},
//			statusField.Eq("cancelled"),
//		).
//		ExecuteWrite(ctx)
func (tb *TransactionBuilder[T]) AddDelete(item T, condition expr.ConditionExpression) *TransactionBuilder[T] {
	tb.writeItems = append(tb.writeItems, TransactWriteItem[T]{
		Operation:           OperationDelete,
		Item:                item,
		ConditionExpression: condition,
	})
	return tb
}

// AddConditionCheck adds a condition check to the write transaction.
//
// Condition checks don't modify data but ensure certain conditions are met.
// If any condition check fails, the entire transaction is rolled back.
//
// Example - Ensure user is active before processing order:
//
//	statusField := expr.GetField[User, string]("status")
//	isVerifiedField := expr.GetField[User, bool]("emailVerified")
//
//	err := db.Transactions().
//		NewWriteTransaction().
//		AddConditionCheck(
//			User{ID: customerID},
//			expr.And(
//				statusField.Eq("active"),
//				isVerifiedField.Eq(true),
//			),
//		).
//		AddPut(order, nil).
//		ExecuteWrite(ctx)
func (tb *TransactionBuilder[T]) AddConditionCheck(item T, condition expr.ConditionExpression) *TransactionBuilder[T] {
	if condition == nil {
		// Cannot add a condition check with nil condition
		// TODO: Should this return an error or log?
		return tb
	}

	tb.writeItems = append(tb.writeItems, TransactWriteItem[T]{
		Operation:           OperationConditionCheck,
		Item:                item,
		ConditionExpression: condition,
	})
	return tb
}

// AddGet adds a Get operation to the read transaction.
//
// Only the key fields need to be populated in the item. The tableName
// parameter specifies which table to read from.
//
// Example - Read multiple related items:
//
//	items, err := db.Transactions().
//		NewGetTransaction().
//		AddGet(User{ID: "user1"}, "users-table").
//		AddGet(Profile{UserID: "user1"}, "profiles-table").
//		AddGet(Settings{UserID: "user1"}, "settings-table").
//		ExecuteGet(ctx)
//
//	if err != nil {
//		return fmt.Errorf("failed to get user data: %w", err)
//	}
//
//	user := items[0].(User)
//	profile := items[1].(Profile)
//	settings := items[2].(Settings)
func (tb *TransactionBuilder[T]) AddGet(item T, tableName string) *TransactionBuilder[T] {
	tb.getItems = append(tb.getItems, TransactGetItem[T]{
		TableName: tableName,
		Item:      item,
	})
	return tb
}

// ExecuteWrite executes all write operations in the transaction.
//
// All operations must succeed or the entire transaction is rolled back.
// If the transaction is cancelled, returns ErrTransactionCancelled.
//
// Example - Order processing transaction:
//
//	err := db.Transactions().
//		NewWriteTransaction().
//		AddPut(order, nil).                                    // Create order
//		AddUpdate(inventory, quantityField.Add(-1), nil).      // Decrement inventory
//		AddUpdate(customer, ordersField.Append(orderID), nil). // Add to customer orders
//		ExecuteWrite(ctx)
//
//	if err != nil {
//		if errors.Is(err, dynamodb.ErrTransactionCancelled) {
//			// One or more conditions failed
//			return fmt.Errorf("order could not be processed")
//		}
//		return fmt.Errorf("transaction failed: %w", err)
//	}
func (tb *TransactionBuilder[T]) ExecuteWrite(ctx context.Context) error {
	if len(tb.writeItems) == 0 {
		return errors.New("no transaction write items provided")
	}

	// Use the input builder from build_tx.go
	inputBuilder := NewTransactionInputBuilder(tb.client)
	input, err := inputBuilder.BuildTransactWriteItemsInput(tb.writeItems, tb.clientToken)
	if err != nil {
		return err // Return build errors directly
	}

	// Execute the transaction
	_, err = tb.client.API.TransactWriteItems(ctx, input)
	if err != nil {
		// Let the error handler process it - it returns wrapped errors
		return tb.errorHandler(err)
	}

	return nil
}

// ExecuteGet executes all get operations in the transaction.
//
// Returns items in the same order they were added to the transaction.
// If an item doesn't exist, its position will contain the zero value.
//
// Example - Check item existence:
//
//	items, err := db.Transactions().
//		NewGetTransaction().
//		AddGet(User{ID: userID}, db.TableName).
//		ExecuteGet(ctx)
//
//	if err != nil {
//		return fmt.Errorf("failed to get user: %w", err)
//	}
//
//	if items[0].HashKey() == "" {
//		// User doesn't exist
//		return ErrUserNotFound
//	}
//
//	user := items[0]
func (tb *TransactionBuilder[T]) ExecuteGet(ctx context.Context) ([]T, error) {
	if len(tb.getItems) == 0 {
		return nil, errors.New("no transaction get items provided")
	}

	// Use the input builder from build_tx.go
	inputBuilder := NewTransactionInputBuilder(tb.client)
	input, err := inputBuilder.BuildTransactGetItemsInput(tb.getItems)
	if err != nil {
		return nil, err // Return build errors directly
	}

	// Execute the transaction
	result, err := tb.client.API.TransactGetItems(ctx, input)
	if err != nil {
		// Let the error handler process it - it returns wrapped errors
		return nil, tb.errorHandler(err)
	}

	// Process results
	resultItems := make([]T, len(tb.getItems))

	for i, res := range result.Responses {
		if res.Item == nil {
			// Item doesn't exist - DynamoDB returns null in the response array for non-existent items in TransactGet.
			// We return the zero value of T for this slot.
			resultItems[i] = tb.client.Prototype
			continue
		}

		// Decode the item
		item, decodeErr := tb.client.DecodeItem(res.Item)
		if decodeErr != nil {
			// If one item fails to decode, return the error. Partial results are not returned.
			return nil, fmt.Errorf("decode transaction item at index %d: %w", i, decodeErr)
		}

		resultItems[i] = item
	}

	return resultItems, nil
}

// WriteTransaction provides a convenient way to build and execute write transactions.
//
// This method creates a transaction builder, passes it to your function,
// and automatically executes the transaction.
//
// Example:
//
//	err := db.WriteTransaction(ctx, func(tx *TransactionBuilder[User]) {
//		tx.AddPut(newUser, pkField.AttributeNotExists())
//		tx.AddUpdate(stats, countField.Add(1), nil)
//	})
func (c *Client[T]) WriteTransaction(ctx context.Context, builderFn func(*TransactionBuilder[T])) error {
	builder := NewTransactionBuilder(c) // Already sets default error handler

	builderFn(builder)

	return builder.ExecuteWrite(ctx)
}

// GetTransaction provides a convenient way to build and execute read transactions.
//
// This method creates a transaction builder, passes it to your function,
// and automatically executes the transaction.
//
// Example:
//
//	items, err := db.GetTransaction(ctx, func(tx *TransactionBuilder[User]) {
//		tx.AddGet(User{ID: "user1"}, db.TableName)
//		tx.AddGet(User{ID: "user2"}, db.TableName)
//	})
func (c *Client[T]) GetTransaction(ctx context.Context, builderFn func(*TransactionBuilder[T])) ([]T, error) {
	builder := NewTransactionBuilder(c) // Already sets default error handler

	builderFn(builder)

	return builder.ExecuteGet(ctx)
}

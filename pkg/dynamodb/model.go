package dynamodb

import (
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Item is the core interface that all DynamoDB items must implement.
//
// Any struct that implements this interface can be used with the type-safe
// DynamoDB client. The interface requires items to provide their key values.
//
// Example:
//
//	type User struct {
//		ID       string `dynamodbav:"pk"`
//		Email    string `dynamodbav:"sk"`
//		Name     string `dynamodbav:"name"`
//		Age      int    `dynamodbav:"age"`
//		Created  time.Time `dynamodbav:"created"`
//	}
//
//	func (u User) HashKey() string { return fmt.Sprintf("USER#%s", u.ID) }
//	func (u User) SortKey() string { return fmt.Sprintf("EMAIL#%s", u.Email) }
//
// For single-key tables (no sort key):
//
//	type Product struct {
//		SKU   string `dynamodbav:"pk"`
//		Name  string `dynamodbav:"name"`
//		Price int    `dynamodbav:"price"`
//	}
//
//	func (p Product) HashKey() string { return p.SKU }
//	func (p Product) SortKey() string { return "" } // No sort key
type Item interface {
	// HashKey returns the partition key value for the item.
	// This value is used to determine which partition the item is stored in.
	HashKey() string

	// SortKey returns the sort key value for the item.
	// For tables with only a partition key, this should return an empty string.
	// For tables with composite keys, this determines the item's position within the partition.
	SortKey() string
}

// KeySchema defines the attribute names used for the table's primary key.
//
// DynamoDB tables can have either:
//   - Simple primary key: Just a hash key (partition key)
//   - Composite primary key: Hash key and sort key (range key)
//
// Example:
//
//	// Simple key schema
//	schema := dynamodb.KeySchema{
//		HashKeyName: "id",
//		SortKeyName: "", // No sort key
//	}
//
//	// Composite key schema
//	schema := dynamodb.KeySchema{
//		HashKeyName: "pk",
//		SortKeyName: "sk",
//	}
type KeySchema struct {
	// HashKeyName is the attribute name for the hash key (partition key).
	// This field is required for all DynamoDB tables.
	HashKeyName string

	// SortKeyName is the attribute name for the sort key (range key).
	// Leave empty for tables with only a partition key.
	SortKeyName string
}

// DefaultKeySchema returns the default key schema with attribute names "pk" and "sk".
//
// This schema follows the single-table design pattern where generic attribute
// names allow multiple entity types to coexist in the same table.
//
// Example:
//
//	db := dynamodb.Must(dynamodb.New[User]("my-table")) // Uses pk/sk
//
//	// Custom schema
//	db := dynamodb.Must(dynamodb.New[Product]("products",
//		dynamodb.WithKeySchema(dynamodb.KeySchema{
//			HashKeyName: "sku",
//			SortKeyName: "version",
//		}),
//	))
func DefaultKeySchema() KeySchema {
	return KeySchema{
		HashKeyName: "pk",
		SortKeyName: "sk",
	}
}

// MarshalItem marshals a Go struct into DynamoDB AttributeValue format.
//
// This is a convenience wrapper around the AWS SDK's attributevalue.MarshalMap.
// The struct should use dynamodbav tags to control marshaling.
//
// Example:
//
//	type User struct {
//		ID   string `dynamodbav:"pk"`
//		Name string `dynamodbav:"name"`
//		Age  int    `dynamodbav:"age,omitempty"`
//	}
//
//	attrs, err := dynamodb.MarshalItem(User{
//		ID:   "user123",
//		Name: "Alice",
//	})
func MarshalItem(item any) (map[string]types.AttributeValue, error) {
	return attributevalue.MarshalMap(item)
}

// UnmarshalItem unmarshals DynamoDB AttributeValues into a Go struct.
//
// This is a convenience wrapper around the AWS SDK's attributevalue.UnmarshalMap.
// The out parameter must be a pointer to the struct to unmarshal into.
//
// Example:
//
//	var user User
//	err := dynamodb.UnmarshalItem(attrs, &user)
//	if err != nil {
//		return fmt.Errorf("failed to unmarshal user: %w", err)
//	}
func UnmarshalItem(attrs map[string]types.AttributeValue, out any) error {
	return attributevalue.UnmarshalMap(attrs, out)
}

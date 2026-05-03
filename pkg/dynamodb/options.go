package dynamodb

import (
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Cursor holds the last evaluated key from a previous query
type Cursor struct {
	hashKey string
	sortKey string
}

// HashKey returns the hash key for the cursor
func (c *Cursor) HashKey() string {
	return c.hashKey
}

// SortKey returns the sort key for the cursor
func (c *Cursor) SortKey() string {
	return c.sortKey
}

// NewCursor creates a new CursorOption
func NewCursor(hashKey, sortKey string) *Cursor {
	return &Cursor{
		hashKey: hashKey,
		sortKey: sortKey,
	}
}

// createLastEvaluatedKeyCursor creates a cursor from the last evaluated key
func createLastEvaluatedKeyCursor(lastEvaluatedKey map[string]types.AttributeValue, keySchema KeySchema) (*Cursor, error) {
	if len(lastEvaluatedKey) == 0 {
		return nil, nil
	}

	hashVal, ok := lastEvaluatedKey[keySchema.HashKeyName].(*types.AttributeValueMemberS)
	if !ok {
		return nil, fmt.Errorf("%w: hash key must be string type", ErrInvalidCursor)
	}

	var sortVal string
	if sortKeyAttr, exists := lastEvaluatedKey[keySchema.SortKeyName]; exists {
		if sv, ok := sortKeyAttr.(*types.AttributeValueMemberS); ok {
			sortVal = sv.Value
		}
	}

	return NewCursor(hashVal.Value, sortVal), nil
}

package expr

import (
	"fmt"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// UpdateExpression defines the interface for update operations that modify DynamoDB items.
// These operations generate parts of a DynamoDB update expression.
type UpdateExpression interface {
	UpdateExpression(ctx *ExpressionContext) (string, error)
}

// updateOption is a concrete implementation of UpdateExpression using a function closure.
type updateOption struct {
	expression func(ctx *ExpressionContext) (string, error)
}

// UpdateExpression generates the update expression string fragment for this specific update.
// It marshals necessary values into the provided ExpressionContext.
func (u *updateOption) UpdateExpression(ctx *ExpressionContext) (string, error) {
	return u.expression(ctx)
}

func NewUpdateOption(expression func(ctx *ExpressionContext) (string, error)) UpdateExpression {
	return &updateOption{
		expression: expression,
	}
}

// --- Basic Field Operations ---

// Set generates an UpdateExpression to set the value of a field.
// This corresponds to the `SET field = :value` operation in DynamoDB update expressions.
func (f Field[T]) Set(val T) UpdateExpression {
	return &updateOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			attrValue := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidExpression, f.FieldPath, val, err)
			}

			ctx.AttrValues[attrValue] = av
			expr := fmt.Sprintf("SET %s = %s", attrPath, attrValue)
			return expr, nil
		},
	}
}

// Remove generates an UpdateExpression to remove a field from an item.
// This corresponds to the `REMOVE field` operation in DynamoDB update expressions.
func (f Field[T]) Remove() UpdateExpression {
	return &updateOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			expr := fmt.Sprintf("REMOVE %s", attrPath)
			return expr, nil
		},
	}
}

// --- Numeric Field Operations ---

// Increment generates an UpdateExpression to atomically increment a numeric field by a given value.
// This corresponds to the `SET field = field + :value` operation.
// Note: This uses SET, not ADD, as ADD is for adding elements to sets or numbers to existing numbers.
func (f Field[T]) Increment(val T) UpdateExpression {
	return &updateOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			attrValue := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidExpression, f.FieldPath, val, err)
			}

			ctx.AttrValues[attrValue] = av
			expr := fmt.Sprintf("SET %s = %s + %s", attrPath, attrPath, attrValue)
			return expr, nil
		},
	}
}

// Decrement generates an UpdateExpression to atomically decrement a numeric field by a given value.
// This corresponds to the `SET field = field - :value` operation.
func (f Field[T]) Decrement(val T) UpdateExpression {
	return &updateOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			attrValue := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidExpression, f.FieldPath, val, err)
			}

			ctx.AttrValues[attrValue] = av
			expr := fmt.Sprintf("SET %s = %s - %s", attrPath, attrPath, attrValue)
			return expr, nil
		},
	}
}

// Add generates an UpdateExpression to add a value to a numeric field or elements to a set field.
// This corresponds to the `ADD field :value` operation.
// For numeric fields, it adds the value to the existing number.
// For set fields, it adds the elements to the set.
func (f Field[T]) Add(val T) UpdateExpression {
	return &updateOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			attrValue := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidExpression, f.FieldPath, val, err)
			}

			ctx.AttrValues[attrValue] = av
			expr := fmt.Sprintf("ADD %s %s", attrPath, attrValue)
			return expr, nil
		},
	}
}

// --- String Set Operations ---

// Set generates an UpdateExpression to replace a string set field with a new set of values.
// This corresponds to the `SET field = :value` operation where :value is a string set (SS).
func (f StringSetField) Set(vals []string) UpdateExpression {
	return &updateOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			attrValue := f.getValuePlaceholder(ctx)

			ctx.AttrValues[attrValue] = &types.AttributeValueMemberSS{Value: vals}
			expr := fmt.Sprintf("SET %s = %s", attrPath, attrValue)
			return expr, nil
		},
	}
}

// Add generates an UpdateExpression to add elements to a string set field.
// If the field does not exist, it creates the set.
// This corresponds to the `ADD field :value` operation where :value is a string set (SS).
func (f StringSetField) Add(vals []string) UpdateExpression {
	return &updateOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			attrValue := f.getValuePlaceholder(ctx)

			ctx.AttrValues[attrValue] = &types.AttributeValueMemberSS{Value: vals}
			expr := fmt.Sprintf("ADD %s %s", attrPath, attrValue)
			return expr, nil
		},
	}
}

// Delete generates an UpdateExpression to remove elements from a string set field.
// This corresponds to the `DELETE field :value` operation where :value is a string set (SS).
func (f StringSetField) Delete(vals []string) UpdateExpression {
	return &updateOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			attrValue := f.getValuePlaceholder(ctx)

			ctx.AttrValues[attrValue] = &types.AttributeValueMemberSS{Value: vals}
			expr := fmt.Sprintf("DELETE %s %s", attrPath, attrValue)
			return expr, nil
		},
	}
}

// --- Number Set Operations ---

// Set generates an UpdateExpression to replace a number set field with a new set of values.
// Numbers are converted to strings as required by DynamoDB Number Sets (NS).
// This corresponds to the `SET field = :value` operation where :value is a number set (NS).
func (f NumberSetField) Set(vals []any) UpdateExpression {
	return &updateOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			attrValue := f.getValuePlaceholder(ctx)

			// Convert the numbers to strings as required by DynamoDB
			stringVals := make([]string, len(vals))
			for i, val := range vals {
				stringVals[i] = fmt.Sprintf("%v", val)
			}

			ctx.AttrValues[attrValue] = &types.AttributeValueMemberNS{Value: stringVals}
			expr := fmt.Sprintf("SET %s = %s", attrPath, attrValue)
			return expr, nil
		},
	}
}

// Add generates an UpdateExpression to add elements to a number set field.
// If the field does not exist, it creates the set. Numbers are converted to strings.
// This corresponds to the `ADD field :value` operation where :value is a number set (NS).
func (f NumberSetField) Add(vals []any) UpdateExpression {
	return &updateOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			attrValue := f.getValuePlaceholder(ctx)

			// Convert the numbers to strings as required by DynamoDB
			stringVals := make([]string, len(vals))
			for i, val := range vals {
				stringVals[i] = fmt.Sprintf("%v", val)
			}

			ctx.AttrValues[attrValue] = &types.AttributeValueMemberNS{Value: stringVals}
			expr := fmt.Sprintf("ADD %s %s", attrPath, attrValue)
			return expr, nil
		},
	}
}

// Delete generates an UpdateExpression to remove elements from a number set field.
// Numbers are converted to strings.
// This corresponds to the `DELETE field :value` operation where :value is a number set (NS).
func (f NumberSetField) Delete(vals []any) UpdateExpression {
	return &updateOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			attrValue := f.getValuePlaceholder(ctx)

			// Convert the numbers to strings as required by DynamoDB
			stringVals := make([]string, len(vals))
			for i, val := range vals {
				stringVals[i] = fmt.Sprintf("%v", val)
			}

			ctx.AttrValues[attrValue] = &types.AttributeValueMemberNS{Value: stringVals}
			expr := fmt.Sprintf("DELETE %s %s", attrPath, attrValue)
			return expr, nil
		},
	}
}

// --- List Operations ---

// Append generates an UpdateExpression to append elements to the end of a list field.
// This uses the `list_append` function: `SET field = list_append(field, :value)`.
func (f ListField[T]) Append(val []T) UpdateExpression {
	return &updateOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			attrValue := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidExpression, f.FieldPath, val, err)
			}

			ctx.AttrValues[attrValue] = av
			expr := fmt.Sprintf("SET %s = list_append(%s, %s)", attrPath, attrPath, attrValue)
			return expr, nil
		},
	}
}

// Prepend generates an UpdateExpression to prepend elements to the beginning of a list field.
// This uses the `list_append` function: `SET field = list_append(:value, field)`.
func (f ListField[T]) Prepend(val []T) UpdateExpression {
	return &updateOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			attrValue := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidExpression, f.FieldPath, val, err)
			}

			ctx.AttrValues[attrValue] = av
			expr := fmt.Sprintf("SET %s = list_append(%s, %s)", attrPath, attrValue, attrPath)
			return expr, nil
		},
	}
}

// --- Map Operations ---

// Set generates an UpdateExpression to replace a map field with a new map value.
// This corresponds to the `SET field = :value` operation where :value is a map (M).
func (f MapField[K, V]) Set(val map[K]V) UpdateExpression {
	return &updateOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			attrValue := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidExpression, f.FieldPath, val, err)
			}

			ctx.AttrValues[attrValue] = av
			expr := fmt.Sprintf("SET %s = %s", attrPath, attrValue)
			return expr, nil
		},
	}
}

// SetAttribute generates an UpdateExpression to set or update a specific attribute within a map field.
// This corresponds to the `SET field.#key = :value` operation.
func (f MapField[K, V]) SetAttribute(key K, val V) UpdateExpression {
	return &updateOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			mapPath := f.getAttributePath(ctx, index)

			keyStr := fmt.Sprintf("%v", key)
			keyPlaceholder := fmt.Sprintf("#key%d", index)
			ctx.AttrNames[keyPlaceholder] = keyStr

			valuePlaceholder := f.getValuePlaceholder(ctx)
			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidExpression, f.FieldPath, val, err)
			}

			ctx.AttrValues[valuePlaceholder] = av
			expr := fmt.Sprintf("SET %s.%s = %s", mapPath, keyPlaceholder, valuePlaceholder)
			return expr, nil
		},
	}
}

// RemoveAttribute generates an UpdateExpression to remove a specific attribute from a map field.
// This corresponds to the `REMOVE field.#key` operation.
func (f MapField[K, V]) RemoveAttribute(key K) UpdateExpression {
	return &updateOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			mapPath := f.getAttributePath(ctx, index)

			keyStr := fmt.Sprintf("%v", key)
			keyPlaceholder := fmt.Sprintf("#key%d", index)
			ctx.AttrNames[keyPlaceholder] = keyStr

			expr := fmt.Sprintf("REMOVE %s.%s", mapPath, keyPlaceholder)
			return expr, nil
		},
	}
}

// CombinedUpdate represents multiple update expressions combined into a single logical unit.
// It allows grouping various SET, REMOVE, ADD, DELETE operations.
type CombinedUpdate struct {
	updates []UpdateExpression
}

// UpdateExpression generates the combined update expression string.
// It aggregates the expressions from all contained updates, managing attribute names and values.
func (c *CombinedUpdate) UpdateExpression(ctx *ExpressionContext) (string, error) {
	if len(c.updates) == 0 {
		return "", nil
	}

	result, err := BuildUpdateExpression(ctx, c.updates)
	if err != nil {
		return "", err
	}

	if result == "" {
		return "", nil
	}

	return result, nil
}

// NewCombinedUpdate creates a new CombinedUpdate from a slice of UpdateExpression instances.
func NewCombinedUpdate(updates ...UpdateExpression) *CombinedUpdate {
	return &CombinedUpdate{
		updates: updates,
	}
}

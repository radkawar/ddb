// Package expr provides a fluent API for building DynamoDB filter expressions.
package expr

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// FilterExpression defines the interface for filter operations used in Scan and Query.
type FilterExpression interface {
	FilterExpression(ctx *ExpressionContext) (string, error)
}

// filterOption implements the FilterExpression interface using a function closure.
type filterOption struct {
	expression func(ctx *ExpressionContext) (string, error)
}

// FilterExpression generates the filter expression string fragment.
func (f *filterOption) FilterExpression(ctx *ExpressionContext) (string, error) {
	return f.expression(ctx)
}

// newFilterOption creates a new FilterExpression from a function.
// Primarily used internally by the Field methods.
func newFilterOption(expression func(ctx *ExpressionContext) (string, error)) FilterExpression {
	return &filterOption{
		expression: expression,
	}
}

// --- Field Filter Operations ---
// These methods are mirrored from conditions.go but return FilterExpression

func (f Field[T]) FilterHasPrefix(prefix string) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholder := f.getValuePlaceholder(ctx)

		ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberS{Value: prefix}
		return fmt.Sprintf("begins_with(%s, %s)", attrPath, valuePlaceholder), nil
	})
}

func (f Field[T]) FilterContains(substring string) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholder := f.getValuePlaceholder(ctx)

		ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberS{Value: substring}
		return fmt.Sprintf("contains(%s, %s)", attrPath, valuePlaceholder), nil
	})
}

func (f Field[T]) FilterEq(val T) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholder := f.getValuePlaceholder(ctx)

		av, err := attributevalue.Marshal(val)
		if err != nil {
			return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidField, f.FieldPath, val, err)
		}
		ctx.AttrValues[valuePlaceholder] = av
		return fmt.Sprintf("%s = %s", attrPath, valuePlaceholder), nil
	})
}

func (f Field[T]) FilterNe(val T) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholder := f.getValuePlaceholder(ctx)

		av, err := attributevalue.Marshal(val)
		if err != nil {
			return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidCondition, f.FieldPath, val, err)
		}
		ctx.AttrValues[valuePlaceholder] = av
		return fmt.Sprintf("%s <> %s", attrPath, valuePlaceholder), nil
	})
}

func (f Field[T]) FilterLt(val T) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholder := f.getValuePlaceholder(ctx)

		av, err := attributevalue.Marshal(val)
		if err != nil {
			return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidCondition, f.FieldPath, val, err)
		}
		ctx.AttrValues[valuePlaceholder] = av
		return fmt.Sprintf("%s < %s", attrPath, valuePlaceholder), nil
	})
}

func (f Field[T]) FilterLe(val T) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholder := f.getValuePlaceholder(ctx)

		av, err := attributevalue.Marshal(val)
		if err != nil {
			return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidCondition, f.FieldPath, val, err)
		}
		ctx.AttrValues[valuePlaceholder] = av
		return fmt.Sprintf("%s <= %s", attrPath, valuePlaceholder), nil
	})
}

func (f Field[T]) FilterGt(val T) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholder := f.getValuePlaceholder(ctx)

		av, err := attributevalue.Marshal(val)
		if err != nil {
			return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidCondition, f.FieldPath, val, err)
		}
		ctx.AttrValues[valuePlaceholder] = av
		return fmt.Sprintf("%s > %s", attrPath, valuePlaceholder), nil
	})
}

func (f Field[T]) FilterGe(val T) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholder := f.getValuePlaceholder(ctx)

		av, err := attributevalue.Marshal(val)
		if err != nil {
			return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidCondition, f.FieldPath, val, err)
		}
		ctx.AttrValues[valuePlaceholder] = av
		return fmt.Sprintf("%s >= %s", attrPath, valuePlaceholder), nil
	})
}

func (f Field[T]) FilterExists() FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		return fmt.Sprintf("attribute_exists(%s)", attrPath), nil
	})
}

func (f Field[T]) FilterNotExists() FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		return fmt.Sprintf("attribute_not_exists(%s)", attrPath), nil
	})
}

func (f Field[T]) FilterBetween(a, b T) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholderA := f.getValuePlaceholder(ctx)
		valuePlaceholderB := f.getValuePlaceholder(ctx)

		avA, err := attributevalue.Marshal(a)
		if err != nil {
			return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidCondition, f.FieldPath, a, err)
		}
		avB, err := attributevalue.Marshal(b)
		if err != nil {
			return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidCondition, f.FieldPath, b, err)
		}

		ctx.AttrValues[valuePlaceholderA] = avA
		ctx.AttrValues[valuePlaceholderB] = avB
		return fmt.Sprintf("%s BETWEEN %s AND %s", attrPath, valuePlaceholderA, valuePlaceholderB), nil
	})
}

// FilterIn checks if the field value is in the list of values
func (f Field[T]) FilterIn(vals ...T) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valueRefs := make([]string, len(vals))
		for i, val := range vals {
			valuePlaceholder := f.getValuePlaceholder(ctx)
			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidCondition, f.FieldPath, val, err)
			}
			ctx.AttrValues[valuePlaceholder] = av
			valueRefs[i] = valuePlaceholder
		}
		return fmt.Sprintf("%s IN (%s)", attrPath, strings.Join(valueRefs, ",")), nil
	})
}

// --- Filter Combination Logic ---

// CombineFilters combines multiple filter expressions with the specified operator
func CombineFilters(filters []FilterExpression, operator string) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		if len(filters) == 0 {
			return "", nil
		}
		exprs := make([]string, 0, len(filters))
		for _, filter := range filters {
			expr, err := filter.FilterExpression(ctx)
			if err != nil {
				// Assuming a similar error wrapping pattern as conditions
				return "", fmt.Errorf("%w: %s: %v", ErrBuildingExpression, expr, err)
			}
			if expr != "" { // Only add non-empty expressions
				exprs = append(exprs, expr)
			}
		}

		if len(exprs) == 0 {
			return "", nil
		}
		if len(exprs) == 1 {
			return exprs[0], nil // No need for parentheses or operator
		}

		return "(" + strings.Join(exprs, " "+operator+" ") + ")", nil
	})
}

// FilterAnd combines multiple filters with AND
func FilterAnd(filters ...FilterExpression) FilterExpression {
	return CombineFilters(filters, "AND")
}

// FilterOr combines multiple filters with OR
func FilterOr(filters ...FilterExpression) FilterExpression {
	return CombineFilters(filters, "OR")
}

// FilterNot negates a filter
func FilterNot(filter FilterExpression) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		expr, err := filter.FilterExpression(ctx)
		if err != nil {
			return "", err
		}
		if expr == "" { // Negating an empty expression is still empty
			return "", nil
		}
		return fmt.Sprintf("NOT (%s)", expr), nil
	})
}

// --- Set/Map/List Specific Filter Operations ---
// Add methods for sets, maps, lists similar to conditions.go, returning FilterExpression

func (f StringSetField) FilterContains(val string) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholder := f.getValuePlaceholder(ctx)

		ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberS{Value: val}
		return fmt.Sprintf("contains(%s, %s)", attrPath, valuePlaceholder), nil
	})
}

func (f NumberSetField) FilterContains(val any) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholder := f.getValuePlaceholder(ctx)

		numberStr := fmt.Sprintf("%v", val)
		ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberN{Value: numberStr}
		return fmt.Sprintf("contains(%s, %s)", attrPath, valuePlaceholder), nil
	})
}

func (f ListField[T]) FilterContains(val T) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholder := f.getValuePlaceholder(ctx)

		av, err := attributevalue.Marshal(val)
		if err != nil {
			return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidCondition, f.FieldPath, val, err)
		}
		ctx.AttrValues[valuePlaceholder] = av
		return fmt.Sprintf("contains(%s, %s)", attrPath, valuePlaceholder), nil
	})
}

// FilterSize creates a SizeField representing the size of the collection
// which can then be used with standard comparison filters (.FilterEq, .FilterGt, etc.)
func (f Field[T]) FilterSize() SizeField {
	return SizeField{
		FieldInfo: f.FieldInfo,
	}
}

// FilterIsEmpty checks if a collection (List, Map, Set) is empty
func (f Field[T]) FilterIsEmpty() FilterExpression {
	return f.FilterSize().FilterEq(0)
}

// --- Map Field Specific Filters ---

// FilterContainsKey checks if a key exists in the map
func (f MapField[K, V]) FilterContainsKey(key K) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		mapPath := f.getAttributePath(ctx, index)

		keyStr := fmt.Sprintf("%v", key)
		keyPlaceholder := fmt.Sprintf("#key%d", index) // Placeholder for the key name
		ctx.AttrNames[keyPlaceholder] = keyStr

		// Use attribute_exists on the nested path
		return fmt.Sprintf("attribute_exists(%s.%s)", mapPath, keyPlaceholder), nil
	})
}

// FilterKeyNotExists checks if a key does not exist in the map
func (f MapField[K, V]) FilterKeyNotExists(key K) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		mapPath := f.getAttributePath(ctx, index)

		keyStr := fmt.Sprintf("%v", key)
		keyPlaceholder := fmt.Sprintf("#key%d", index)
		ctx.AttrNames[keyPlaceholder] = keyStr

		// Use attribute_not_exists on the nested path
		return fmt.Sprintf("attribute_not_exists(%s.%s)", mapPath, keyPlaceholder), nil
	})
}

// GetMapKeyFilter creates a Field[V] representing a specific key within the map,
// allowing standard filters to be applied to the value associated with that key.
func (f MapField[K, V]) GetMapKeyFilter(key K) Field[V] {
	keyStr := fmt.Sprintf("%v", key)
	// We need to ensure the key itself is handled correctly in getAttributePath
	return Field[V]{
		FieldInfo: FieldInfo{
			FieldPath:     fmt.Sprintf("%s.%s", f.FieldPath, keyStr),     // Internal path representation
			AttributeName: fmt.Sprintf("%s.%s", f.AttributeName, keyStr), // Path used in expressions (will be handled by getAttributePath)
		},
	}
}

// --- List Field Specific Filters ---

// GetListIndexFilter creates a Field[T] representing a specific element within the list by its index,
// allowing standard filters to be applied to that element.
func (f ListField[T]) GetListIndexFilter(index int) Field[T] {
	return Field[T]{
		FieldInfo: FieldInfo{
			FieldPath:     fmt.Sprintf("%s[%d]", f.FieldPath, index),     // Internal path representation
			AttributeName: fmt.Sprintf("%s[%d]", f.AttributeName, index), // Path used in expressions (will be handled by getAttributePath)
		},
	}
}

// --- SizeField Filter Methods ---

// FilterEq creates an equals filter on the size
func (f SizeField) FilterEq(val int) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholder := f.getValuePlaceholder(ctx)

		ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", val)}
		return fmt.Sprintf("size(%s) = %s", attrPath, valuePlaceholder), nil
	})
}

// FilterNe creates a not equals filter on the size
func (f SizeField) FilterNe(val int) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholder := f.getValuePlaceholder(ctx)

		ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", val)}
		return fmt.Sprintf("size(%s) <> %s", attrPath, valuePlaceholder), nil
	})
}

// FilterGt creates a greater than filter on the size
func (f SizeField) FilterGt(val int) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholder := f.getValuePlaceholder(ctx)

		ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", val)}
		return fmt.Sprintf("size(%s) > %s", attrPath, valuePlaceholder), nil
	})
}

// FilterGe creates a greater than or equal filter on the size
func (f SizeField) FilterGe(val int) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholder := f.getValuePlaceholder(ctx)

		ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", val)}
		return fmt.Sprintf("size(%s) >= %s", attrPath, valuePlaceholder), nil
	})
}

// FilterLt creates a less than filter on the size
func (f SizeField) FilterLt(val int) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholder := f.getValuePlaceholder(ctx)

		ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", val)}
		return fmt.Sprintf("size(%s) < %s", attrPath, valuePlaceholder), nil
	})
}

// FilterLe creates a less than or equal filter on the size
func (f SizeField) FilterLe(val int) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholder := f.getValuePlaceholder(ctx)

		ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", val)}
		return fmt.Sprintf("size(%s) <= %s", attrPath, valuePlaceholder), nil
	})
}

// FilterBetween creates a between filter on the size
func (f SizeField) FilterBetween(start, end int) FilterExpression {
	return newFilterOption(func(ctx *ExpressionContext) (string, error) {
		index := len(ctx.AttrNames)
		attrPath := f.getAttributePath(ctx, index)
		valuePlaceholderA := f.getValuePlaceholder(ctx)
		valuePlaceholderB := f.getValuePlaceholder(ctx)

		ctx.AttrValues[valuePlaceholderA] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", start)}
		ctx.AttrValues[valuePlaceholderB] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", end)}
		return fmt.Sprintf("size(%s) BETWEEN %s AND %s", attrPath, valuePlaceholderA, valuePlaceholderB), nil
	})
}

package expr

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type ConditionExpression interface {
	ConditionExpression(ctx *ExpressionContext) (string, error)
}

type KeyConditionExpression interface {
	KeyConditionExpression(ctx *ExpressionContext) (string, error)
}

// conditionOption implements the Option interface for conditions
type conditionOption struct {
	expression func(ctx *ExpressionContext) (string, error)
}

// ConditionExpression generates the condition expression
func (c *conditionOption) ConditionExpression(ctx *ExpressionContext) (string, error) {
	return c.expression(ctx)
}

// KeyConditionExpression implements the KeyConditionExpression interface
func (c *conditionOption) KeyConditionExpression(ctx *ExpressionContext) (string, error) {
	return c.expression(ctx)
}

func NewConditionOption(expression func(ctx *ExpressionContext) (string, error)) ConditionExpression {
	return &conditionOption{
		expression: expression,
	}
}

func (f Field[T]) HasPrefix(prefix string) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberS{Value: prefix}
			return fmt.Sprintf("begins_with(%s, %s)", attrPath, valuePlaceholder), nil
		},
	}
}

func (f Field[T]) Contains(substring string) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberS{Value: substring}
			return fmt.Sprintf("contains(%s, %s)", attrPath, valuePlaceholder), nil
		},
	}
}

func (f Field[T]) Eq(val T) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidField, f.FieldPath, val, err)
			}
			ctx.AttrValues[valuePlaceholder] = av
			return fmt.Sprintf("%s = %s", attrPath, valuePlaceholder), nil
		},
	}
}

// Ne creates a not-equals condition
func (f Field[T]) Ne(val T) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidCondition, f.FieldPath, val, err)
			}
			ctx.AttrValues[valuePlaceholder] = av
			return fmt.Sprintf("%s <> %s", attrPath, valuePlaceholder), nil
		},
	}
}

// Lt creates a less-than condition
func (f Field[T]) Lt(val T) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidCondition, f.FieldPath, val, err)
			}
			ctx.AttrValues[valuePlaceholder] = av
			return fmt.Sprintf("%s < %s", attrPath, valuePlaceholder), nil
		},
	}
}

// Le creates a less-than-or-equal condition
func (f Field[T]) Le(val T) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidCondition, f.FieldPath, val, err)
			}
			ctx.AttrValues[valuePlaceholder] = av
			return fmt.Sprintf("%s <= %s", attrPath, valuePlaceholder), nil
		},
	}
}

// Gt creates a greater-than condition
func (f Field[T]) Gt(val T) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidCondition, f.FieldPath, val, err)
			}
			ctx.AttrValues[valuePlaceholder] = av
			return fmt.Sprintf("%s > %s", attrPath, valuePlaceholder), nil
		},
	}
}

// Ge creates a greater-than-or-equal condition
func (f Field[T]) Ge(val T) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidCondition, f.FieldPath, val, err)
			}
			ctx.AttrValues[valuePlaceholder] = av
			return fmt.Sprintf("%s >= %s", attrPath, valuePlaceholder), nil
		},
	}
}

// Exists creates an attribute-exists condition
func (f Field[T]) Exists() ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			return fmt.Sprintf("attribute_exists(%s)", attrPath), nil
		},
	}
}

// NotExists creates an attribute-not-exists condition
func (f Field[T]) NotExists() ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			return fmt.Sprintf("attribute_not_exists(%s)", attrPath), nil
		},
	}
}

// Between creates a between condition
func (f Field[T]) Between(a, b T) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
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
		},
	}
}

// In creates an IN condition
func (f Field[T]) In(vals ...T) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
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
		},
	}
}

// And combines multiple conditions with AND
func And(conditions ...ConditionExpression) ConditionExpression {
	return CombineConditions(conditions, "AND")
}

// Or combines multiple conditions with OR
func Or(conditions ...ConditionExpression) ConditionExpression {
	return CombineConditions(conditions, "OR")
}

// Not negates a condition
func Not(condition ConditionExpression) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			expr, err := condition.ConditionExpression(ctx)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("NOT (%s)", expr), nil
		},
	}
}

// --- StringSet Conditions ---

// Contains checks if a string set contains a specific value
func (f StringSetField) Contains(val string) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberS{Value: val}
			return fmt.Sprintf("contains(%s, %s)", attrPath, valuePlaceholder), nil
		},
	}
}

// ContainsAll checks if a string set contains all the specified values
func (f StringSetField) ContainsAll(vals []string) ConditionExpression {
	if len(vals) == 0 {
		return &conditionOption{
			expression: func(ctx *ExpressionContext) (string, error) {
				return "true", nil
			},
		}
	}

	conditions := make([]ConditionExpression, len(vals))
	for i, val := range vals {
		conditions[i] = f.Contains(val)
	}
	return And(conditions...)
}

// ContainsAny checks if a string set contains any of the specified values
func (f StringSetField) ContainsAny(vals []string) ConditionExpression {
	if len(vals) == 0 {
		return &conditionOption{
			expression: func(ctx *ExpressionContext) (string, error) {
				return "false", nil
			},
		}
	}

	conditions := make([]ConditionExpression, len(vals))
	for i, val := range vals {
		conditions[i] = f.Contains(val)
	}
	return Or(conditions...)
}

// Size checks the size of the string set against a condition
func (f StringSetField) Size() SizeField {
	return SizeField{
		FieldInfo: f.FieldInfo,
	}
}

// IsEmpty checks if the string set is empty
func (f StringSetField) IsEmpty() ConditionExpression {
	return f.Size().Eq(0)
}

// --- NumberSet Conditions ---

// Contains checks if a number set contains a specific value
func (f NumberSetField) Contains(val any) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			// Format the number correctly for DynamoDB
			numberStr := fmt.Sprintf("%v", val)
			ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberN{Value: numberStr}

			return fmt.Sprintf("contains(%s, %s)", attrPath, valuePlaceholder), nil
		},
	}
}

// Size checks the size of the number set against a condition
func (f NumberSetField) Size() SizeField {
	return SizeField{
		FieldInfo: f.FieldInfo,
	}
}

// IsEmpty checks if the number set is empty
func (f NumberSetField) IsEmpty() ConditionExpression {
	return f.Size().Eq(0)
}

// --- BinarySet Conditions ---

// Size checks the size of the binary set against a condition
func (f BinarySetField) Size() SizeField {
	return SizeField{
		FieldInfo: f.FieldInfo,
	}
}

// IsEmpty checks if the binary set is empty
func (f BinarySetField) IsEmpty() ConditionExpression {
	return f.Size().Eq(0)
}

// --- Map Field Conditions ---

// ContainsKey checks if a key exists in the map
func (f MapField[K, V]) ContainsKey(key K) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			mapPath := f.getAttributePath(ctx, index)

			keyStr := fmt.Sprintf("%v", key)
			keyPlaceholder := fmt.Sprintf("#key%d", index)
			ctx.AttrNames[keyPlaceholder] = keyStr

			return fmt.Sprintf("attribute_exists(%s.%s)", mapPath, keyPlaceholder), nil
		},
	}
}

// KeyNotExists checks if a key does not exist in the map
func (f MapField[K, V]) KeyNotExists(key K) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			mapPath := f.getAttributePath(ctx, index)

			keyStr := fmt.Sprintf("%v", key)
			keyPlaceholder := fmt.Sprintf("#key%d", index)
			ctx.AttrNames[keyPlaceholder] = keyStr

			return fmt.Sprintf("attribute_not_exists(%s.%s)", mapPath, keyPlaceholder), nil
		},
	}
}

// GetMapKey gets a field representing a specific map key for chaining conditions
func (f MapField[K, V]) GetMapKey(key K) Field[V] {
	keyStr := fmt.Sprintf("%v", key)
	return Field[V]{
		FieldInfo: FieldInfo{
			FieldPath:     fmt.Sprintf("%s.%s", f.FieldPath, keyStr),
			AttributeName: fmt.Sprintf("%s.%s", f.AttributeName, keyStr),
		},
	}
}

// KeyEq checks if a specific map key equals a value
func (f MapField[K, V]) KeyEq(key K, val V) ConditionExpression {
	return f.GetMapKey(key).Eq(val)
}

// KeyNe checks if a specific map key is not equal to a value
func (f MapField[K, V]) KeyNe(key K, val V) ConditionExpression {
	return f.GetMapKey(key).Ne(val)
}

// KeyLt checks if a specific map key is less than a value
func (f MapField[K, V]) KeyLt(key K, val V) ConditionExpression {
	return f.GetMapKey(key).Lt(val)
}

// KeyLe checks if a specific map key is less than or equal to a value
func (f MapField[K, V]) KeyLe(key K, val V) ConditionExpression {
	return f.GetMapKey(key).Le(val)
}

// KeyGt checks if a specific map key is greater than a value
func (f MapField[K, V]) KeyGt(key K, val V) ConditionExpression {
	return f.GetMapKey(key).Gt(val)
}

// KeyGe checks if a specific map key is greater than or equal to a value
func (f MapField[K, V]) KeyGe(key K, val V) ConditionExpression {
	return f.GetMapKey(key).Ge(val)
}

// Size gets the size of the map
func (f MapField[K, V]) Size() SizeField {
	return SizeField{
		FieldInfo: f.FieldInfo,
	}
}

// IsEmpty checks if the map is empty
func (f MapField[K, V]) IsEmpty() ConditionExpression {
	return f.Size().Eq(0)
}

// --- List Field Conditions ---

// Size checks the size of the list against a condition
func (f ListField[T]) Size() SizeField {
	return SizeField{
		FieldInfo: f.FieldInfo,
	}
}

// IsEmpty checks if the list is empty
func (f ListField[T]) IsEmpty() ConditionExpression {
	return f.Size().Eq(0)
}

// GetIndex returns a Field for a specific list element to apply conditions on it
func (f ListField[T]) GetIndex(index int) Field[T] {
	return Field[T]{
		FieldInfo: FieldInfo{
			FieldPath:     fmt.Sprintf("%s[%d]", f.FieldPath, index),
			AttributeName: fmt.Sprintf("%s[%d]", f.AttributeName, index),
		},
	}
}

// Contains checks if any element in the list matches a value
func (f ListField[T]) Contains(val T) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidCondition, f.FieldPath, val, err)
			}
			ctx.AttrValues[valuePlaceholder] = av
			return fmt.Sprintf("contains(%s, %s)", attrPath, valuePlaceholder), nil
		},
	}
}

// KeyAnd combines a hash key condition with a sort key condition
func KeyAnd(hashCond, sortCond KeyConditionExpression) KeyConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			hashExpr, err := hashCond.KeyConditionExpression(ctx)
			if err != nil {
				return "", err
			}

			sortExpr, err := sortCond.KeyConditionExpression(ctx)
			if err != nil {
				return "", err
			}

			return fmt.Sprintf("(%s) AND (%s)", hashExpr, sortExpr), nil
		},
	}
}

// HashKeyField is a specialized field type for hash key conditions
type HashKeyField struct {
	FieldInfo
}

// NewHashKeyField creates a new hash key field with the given name
func NewHashKeyField(name string) HashKeyField {
	return HashKeyField{
		FieldInfo: FieldInfo{
			FieldPath:     name,
			AttributeName: name,
		},
	}
}

// Eq is the only operation allowed for hash keys in key conditions
func (f HashKeyField) Eq(val any) KeyConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidField, f.FieldPath, val, err)
			}
			ctx.AttrValues[valuePlaceholder] = av
			return fmt.Sprintf("%s = %s", attrPath, valuePlaceholder), nil
		},
	}
}

// SortKeyField is a specialized field type for sort key conditions
type SortKeyField struct {
	FieldInfo
}

// NewSortKeyField creates a new sort key field with the given name
func NewSortKeyField(name string) SortKeyField {
	return SortKeyField{
		FieldInfo: FieldInfo{
			FieldPath:     name,
			AttributeName: name,
		},
	}
}

// Eq creates an equals condition for sort keys
func (f SortKeyField) Eq(val any) KeyConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidField, f.FieldPath, val, err)
			}
			ctx.AttrValues[valuePlaceholder] = av
			return fmt.Sprintf("%s = %s", attrPath, valuePlaceholder), nil
		},
	}
}

// Lt creates a less-than condition for sort keys
func (f SortKeyField) Lt(val any) KeyConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidField, f.FieldPath, val, err)
			}
			ctx.AttrValues[valuePlaceholder] = av
			return fmt.Sprintf("%s < %s", attrPath, valuePlaceholder), nil
		},
	}
}

// Le creates a less-than-or-equal condition for sort keys
func (f SortKeyField) Le(val any) KeyConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidField, f.FieldPath, val, err)
			}
			ctx.AttrValues[valuePlaceholder] = av
			return fmt.Sprintf("%s <= %s", attrPath, valuePlaceholder), nil
		},
	}
}

// Gt creates a greater-than condition for sort keys
func (f SortKeyField) Gt(val any) KeyConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidField, f.FieldPath, val, err)
			}
			ctx.AttrValues[valuePlaceholder] = av
			return fmt.Sprintf("%s > %s", attrPath, valuePlaceholder), nil
		},
	}
}

// Ge creates a greater-than-or-equal condition for sort keys
func (f SortKeyField) Ge(val any) KeyConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(val)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidField, f.FieldPath, val, err)
			}
			ctx.AttrValues[valuePlaceholder] = av
			return fmt.Sprintf("%s >= %s", attrPath, valuePlaceholder), nil
		},
	}
}

// Between creates a between condition for sort keys
func (f SortKeyField) Between(start, end any) KeyConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholderA := f.getValuePlaceholder(ctx)
			valuePlaceholderB := f.getValuePlaceholder(ctx)

			avA, err := attributevalue.Marshal(start)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidField, f.FieldPath, start, err)
			}
			avB, err := attributevalue.Marshal(end)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidField, f.FieldPath, end, err)
			}

			ctx.AttrValues[valuePlaceholderA] = avA
			ctx.AttrValues[valuePlaceholderB] = avB
			return fmt.Sprintf("%s BETWEEN %s AND %s", attrPath, valuePlaceholderA, valuePlaceholderB), nil
		},
	}
}

// BeginsWith creates a begins_with condition for sort keys
func (f SortKeyField) BeginsWith(prefix any) KeyConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			av, err := attributevalue.Marshal(prefix)
			if err != nil {
				return "", fmt.Errorf("%w: field %s value %v: %v", ErrInvalidField, f.FieldPath, prefix, err)
			}
			ctx.AttrValues[valuePlaceholder] = av
			return fmt.Sprintf("begins_with(%s, %s)", attrPath, valuePlaceholder), nil
		},
	}
}

// --- SizeField Condition Methods ---

// Eq creates an equals condition on the size
func (f SizeField) Eq(val int) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", val)}
			return fmt.Sprintf("size(%s) = %s", attrPath, valuePlaceholder), nil
		},
	}
}

// Ne creates a not equals condition on the size
func (f SizeField) Ne(val int) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", val)}
			return fmt.Sprintf("size(%s) <> %s", attrPath, valuePlaceholder), nil
		},
	}
}

// Gt creates a greater than condition on the size
func (f SizeField) Gt(val int) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", val)}
			return fmt.Sprintf("size(%s) > %s", attrPath, valuePlaceholder), nil
		},
	}
}

// Ge creates a greater than or equal condition on the size
func (f SizeField) Ge(val int) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", val)}
			return fmt.Sprintf("size(%s) >= %s", attrPath, valuePlaceholder), nil
		},
	}
}

// Lt creates a less than condition on the size
func (f SizeField) Lt(val int) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", val)}
			return fmt.Sprintf("size(%s) < %s", attrPath, valuePlaceholder), nil
		},
	}
}

// Le creates a less than or equal condition on the size
func (f SizeField) Le(val int) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholder := f.getValuePlaceholder(ctx)

			ctx.AttrValues[valuePlaceholder] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", val)}
			return fmt.Sprintf("size(%s) <= %s", attrPath, valuePlaceholder), nil
		},
	}
}

// Between creates a between condition on the size
func (f SizeField) Between(start, end int) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			index := len(ctx.AttrNames)
			attrPath := f.getAttributePath(ctx, index)
			valuePlaceholderA := f.getValuePlaceholder(ctx)
			valuePlaceholderB := f.getValuePlaceholder(ctx)

			ctx.AttrValues[valuePlaceholderA] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", start)}
			ctx.AttrValues[valuePlaceholderB] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", end)}
			return fmt.Sprintf("size(%s) BETWEEN %s AND %s", attrPath, valuePlaceholderA, valuePlaceholderB), nil
		},
	}
}

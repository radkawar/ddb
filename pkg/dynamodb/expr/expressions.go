// Package expr provides common functionality for building expressions
package expr

import (
	"fmt"
	"maps"
	"strings"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Expression is a common interface for both condition and update expressions
type Expression any

type ExpressionContext struct {
	AttrNames  map[string]string
	AttrValues map[string]types.AttributeValue
	UsedPaths  map[string]int
}

// NewExpressionContext creates a new context for building expressions
func NewExpressionContext() *ExpressionContext {
	return &ExpressionContext{
		AttrNames:  make(map[string]string),
		AttrValues: make(map[string]types.AttributeValue),
		UsedPaths:  make(map[string]int),
	}
}

// ExpressionBuilder provides common functionality for building expressions
type ExpressionBuilder struct {
	FieldInfo FieldInfo
}

// GetAttributePath generates an attribute path with appropriate placeholders
func (eb *ExpressionBuilder) GetAttributePath(ctx *ExpressionContext, index int) string {
	return eb.FieldInfo.getAttributePath(ctx, index)
}

// GetValuePlaceholder creates a unique placeholder for a value
func (eb *ExpressionBuilder) GetValuePlaceholder(ctx *ExpressionContext) string {
	return eb.FieldInfo.getValuePlaceholder(ctx)
}

// MarshalValue marshals a value into a DynamoDB attribute value
func MarshalValue[T any](val T) (types.AttributeValue, error) {
	return attributevalue.Marshal(val)
}

// MarshalValueWithError marshals a value and wraps the error appropriately
func MarshalValueWithError[T any](val T, fieldPath string) (types.AttributeValue, error) {
	av, err := attributevalue.Marshal(val)
	if err != nil {
		return nil, fmt.Errorf("%w: field %s value %v: %v", ErrInvalidField, fieldPath, val, err)
	}
	return av, nil
}

// AddAttributeToContext adds a marshaled value to the context
// func AddAttributeToContext(ctx *ExpressionContext, placeholder string, val types.AttributeValue) {
// 	ctx.AttrValues[placeholder] = val
// }

// CreateStringSetValue creates a string set value for DynamoDB
func CreateStringSetValue(vals []string) types.AttributeValue {
	return &types.AttributeValueMemberSS{Value: vals}
}

// CreateNumberSetValue creates a number set value for DynamoDB
func CreateNumberSetValue(vals []any) types.AttributeValue {
	// Convert the numbers to strings as required by DynamoDB
	stringVals := make([]string, len(vals))
	for i, val := range vals {
		stringVals[i] = fmt.Sprintf("%v", val)
	}
	return &types.AttributeValueMemberNS{Value: stringVals}
}

// BuildConditionExpression processes multiple condition expressions into a single expression
func BuildConditionExpression(ctx *ExpressionContext, conditions []ConditionExpression) (string, error) {
	if len(conditions) == 0 {
		return "", nil
	}

	exprs := make([]string, 0, len(conditions))
	for _, cond := range conditions {
		expr, err := cond.ConditionExpression(ctx)
		if err != nil {
			return "", fmt.Errorf("%w: %s: %v", ErrBuildingExpression, expr, err)
		}
		if expr != "" {
			exprs = append(exprs, expr)
		}
	}

	if len(exprs) == 0 {
		return "", nil
	}

	return strings.Join(exprs, " AND "), nil
}

// BuildFilterExpression processes multiple filter expressions into a single expression string.
// It populates the ExpressionContext with necessary attribute names and values.
func BuildFilterExpression(ctx *ExpressionContext, filters []FilterExpression) (string, error) {
	if len(filters) == 0 {
		return "", nil
	}

	exprs := make([]string, 0, len(filters))
	for _, filter := range filters {
		// Each FilterExpression call potentially adds to ctx.AttrNames and ctx.AttrValues
		expr, err := filter.FilterExpression(ctx)
		if err != nil {
			return "", fmt.Errorf("%w: %s: %v", ErrBuildingExpression, expr, err) // Reuse error handling
		}
		if expr != "" { // Only include non-empty expressions
			exprs = append(exprs, expr)
		}
	}

	if len(exprs) == 0 {
		return "", nil
	}

	// By convention, multiple top-level filters are joined by AND
	return strings.Join(exprs, " AND "), nil
}

// CombineConditions combines multiple condition expressions with the specified operator
func CombineConditions(conditions []ConditionExpression, operator string) ConditionExpression {
	return &conditionOption{
		expression: func(ctx *ExpressionContext) (string, error) {
			if len(conditions) == 0 {
				return "", nil
			}
			exprs := make([]string, 0, len(conditions))
			for _, cond := range conditions {
				expr, err := cond.ConditionExpression(ctx)
				if err != nil {
					return "", fmt.Errorf("%w: %s: %v", ErrBuildingExpression, expr, err)
				}
				exprs = append(exprs, expr)
			}
			return "(" + strings.Join(exprs, " "+operator+" ") + ")", nil
		},
	}
}

// BuildUpdateExpression processes multiple update expressions into a single expression
func BuildUpdateExpression(ctx *ExpressionContext, updates []UpdateExpression) (string, error) {
	if len(updates) == 0 {
		return "", nil
	}

	setExprs := []string{}
	addExprs := []string{}
	removeExprs := []string{}
	deleteExprs := []string{}

	for _, update := range updates {
		expr, err := update.UpdateExpression(ctx)
		if err != nil {
			return "", err
		}
		if expr != "" {
			parts := strings.SplitN(expr, " ", 2)
			if len(parts) >= 2 {
				switch parts[0] {
				case "SET":
					setExprs = append(setExprs, parts[1])
				case "ADD":
					addExprs = append(addExprs, parts[1])
				case "REMOVE":
					removeExprs = append(removeExprs, parts[1])
				case "DELETE":
					deleteExprs = append(deleteExprs, parts[1])
				}
			}
		}
	}

	var finalExprs []string
	if len(setExprs) > 0 {
		finalExprs = append(finalExprs, "SET "+strings.Join(setExprs, ", "))
	}
	if len(addExprs) > 0 {
		finalExprs = append(finalExprs, "ADD "+strings.Join(addExprs, ", "))
	}
	if len(removeExprs) > 0 {
		finalExprs = append(finalExprs, "REMOVE "+strings.Join(removeExprs, ", "))
	}
	if len(deleteExprs) > 0 {
		finalExprs = append(finalExprs, "DELETE "+strings.Join(deleteExprs, ", "))
	}

	if len(finalExprs) == 0 {
		return "", nil
	}

	return strings.Join(finalExprs, " "), nil
}

// ApplyExpressionAttributes applies expression attributes from the context to the input object.
// It intelligently merges attribute names and values with any pre-existing ones on the input,
// particularly important for QueryInput which might have attributes from KeyConditionExpression.
func ApplyExpressionAttributes(ctx *ExpressionContext, input any) {
	// Extract expression attribute names and values from context
	attrNames := ctx.AttrNames
	attrValues := ctx.AttrValues

	// Skip if the context generated no attributes
	if len(attrNames) == 0 && len(attrValues) == 0 {
		return
	}

	// Apply based on input type
	switch i := input.(type) {
	case *dynamodb.PutItemInput:
		if len(attrNames) > 0 {
			i.ExpressionAttributeNames = attrNames
		}
		if len(attrValues) > 0 {
			i.ExpressionAttributeValues = attrValues
		}
	case *dynamodb.UpdateItemInput:
		if len(attrNames) > 0 {
			i.ExpressionAttributeNames = attrNames
		}
		if len(attrValues) > 0 {
			i.ExpressionAttributeValues = attrValues
		}
	case *dynamodb.DeleteItemInput:
		if len(attrNames) > 0 {
			i.ExpressionAttributeNames = attrNames
		}
		if len(attrValues) > 0 {
			i.ExpressionAttributeValues = attrValues
		}
	case *dynamodb.QueryInput:
		if len(attrNames) > 0 {
			if i.ExpressionAttributeNames == nil {
				i.ExpressionAttributeNames = make(map[string]string)
			}
			// Merge context names into existing names
			maps.Copy(i.ExpressionAttributeNames, attrNames)
		}
		if len(attrValues) > 0 {
			if i.ExpressionAttributeValues == nil {
				i.ExpressionAttributeValues = make(map[string]types.AttributeValue)
			}
			// Merge context values into existing values (context values take precedence if keys conflict)
			maps.Copy(i.ExpressionAttributeValues, attrValues)
		}
	case *dynamodb.ScanInput:
		if len(attrNames) > 0 {
			// Scan starts with nil attributes, so direct assignment is fine
			i.ExpressionAttributeNames = attrNames
		}
		if len(attrValues) > 0 {
			// Scan starts with nil attributes, so direct assignment is fine
			i.ExpressionAttributeValues = attrValues
		}
	}
}

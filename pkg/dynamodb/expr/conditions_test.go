package expr_test

import (
	"fmt"
	"strings"
	"testing"

	e "github.com/radkawar/ddb/pkg/dynamodb/expr"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type testItemForFieldsConditions struct {
	ID         string            `dynamodbav:"id"`
	Name       string            `dynamodbav:"name"`
	Value      int               `dynamodbav:"value"`
	Tags       []string          `dynamodbav:"tags"`
	Attributes map[string]string `dynamodbav:"attributes"`
	Numbers    []int             `dynamodbav:"numbers"`
}

func TestFieldConditions(t *testing.T) {
	// Using the test item type defined in internal_test.go
	t.Run("HasPrefix", func(t *testing.T) {
		nameField := e.GetField[testItemForFieldsConditions, string]("name")
		condition := nameField.HasPrefix("test")

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "begins_with") {
			t.Errorf("expr = %v, want to contain begins_with", expr)
		}
		if len(ctx.AttrNames) == 0 {
			t.Error("attribute names is empty, want non-empty")
		}
		if len(ctx.AttrValues) == 0 {
			t.Error("attribute values is empty, want non-empty")
		}
	})

	t.Run("Contains", func(t *testing.T) {
		nameField := e.GetField[testItemForFieldsConditions, string]("name")
		condition := nameField.Contains("test")

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "contains") {
			t.Errorf("expr = %v, want to contain contains", expr)
		}
		if len(ctx.AttrNames) == 0 {
			t.Error("attribute names is empty, want non-empty")
		}
		if len(ctx.AttrValues) == 0 {
			t.Error("attribute values is empty, want non-empty")
		}
	})

	t.Run("Eq", func(t *testing.T) {
		nameField := e.GetField[testItemForFieldsConditions, string]("name")
		condition := nameField.Eq("test-value")

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "=") {
			t.Errorf("expr = %v, want to contain =", expr)
		}
		if len(ctx.AttrNames) == 0 {
			t.Error("attribute names is empty, want non-empty")
		}
		if len(ctx.AttrValues) == 0 {
			t.Error("attribute values is empty, want non-empty")
		}
	})

	t.Run("Ne", func(t *testing.T) {
		nameField := e.GetField[testItemForFieldsConditions, string]("name")
		condition := nameField.Ne("test-value")

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "<>") {
			t.Errorf("expr = %v, want to contain <>", expr)
		}
		if len(ctx.AttrNames) == 0 {
			t.Error("attribute names is empty, want non-empty")
		}
		if len(ctx.AttrValues) == 0 {
			t.Error("attribute values is empty, want non-empty")
		}
	})

	t.Run("Lt", func(t *testing.T) {
		valueField := e.GetField[testItemForFieldsConditions, int]("value")
		condition := valueField.Lt(100)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "<") {
			t.Errorf("expr = %v, want to contain <", expr)
		}
		if len(ctx.AttrNames) == 0 {
			t.Error("attribute names is empty, want non-empty")
		}
		if len(ctx.AttrValues) == 0 {
			t.Error("attribute values is empty, want non-empty")
		}
	})

	t.Run("Le", func(t *testing.T) {
		valueField := e.GetField[testItemForFieldsConditions, int]("value")
		condition := valueField.Le(100)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "<=") {
			t.Errorf("expr = %v, want to contain <=", expr)
		}
		if len(ctx.AttrNames) == 0 {
			t.Error("attribute names is empty, want non-empty")
		}
		if len(ctx.AttrValues) == 0 {
			t.Error("attribute values is empty, want non-empty")
		}
	})

	t.Run("Gt", func(t *testing.T) {
		valueField := e.GetField[testItemForFieldsConditions, int]("value")
		condition := valueField.Gt(100)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, ">") {
			t.Errorf("expr = %v, want to contain >", expr)
		}
		if len(ctx.AttrNames) == 0 {
			t.Error("attribute names is empty, want non-empty")
		}
		if len(ctx.AttrValues) == 0 {
			t.Error("attribute values is empty, want non-empty")
		}
	})

	t.Run("Ge", func(t *testing.T) {
		valueField := e.GetField[testItemForFieldsConditions, int]("value")
		condition := valueField.Ge(100)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, ">=") {
			t.Errorf("expr = %v, want to contain >=", expr)
		}
		if len(ctx.AttrNames) == 0 {
			t.Error("attribute names is empty, want non-empty")
		}
		if len(ctx.AttrValues) == 0 {
			t.Error("attribute values is empty, want non-empty")
		}
	})

	t.Run("Exists", func(t *testing.T) {
		nameField := e.GetField[testItemForFieldsConditions, string]("name")
		condition := nameField.Exists()

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "attribute_exists") {
			t.Errorf("expr = %v, want to contain attribute_exists", expr)
		}
		if len(ctx.AttrNames) == 0 {
			t.Error("attribute names is empty, want non-empty")
		}
		if len(ctx.AttrValues) != 0 {
			t.Errorf("attribute values = %v, want empty", ctx.AttrValues)
		}
	})

	t.Run("NotExists", func(t *testing.T) {
		nameField := e.GetField[testItemForFieldsConditions, string]("name")
		condition := nameField.NotExists()

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "attribute_not_exists") {
			t.Errorf("expr = %v, want to contain attribute_not_exists", expr)
		}
		if len(ctx.AttrNames) == 0 {
			t.Error("attribute names is empty, want non-empty")
		}
		if len(ctx.AttrValues) != 0 {
			t.Errorf("attribute values = %v, want empty", ctx.AttrValues)
		}
	})

	t.Run("Between", func(t *testing.T) {
		valueField := e.GetField[testItemForFieldsConditions, int]("value")
		condition := valueField.Between(50, 150)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "BETWEEN") {
			t.Errorf("expr = %v, want to contain BETWEEN", expr)
		}
		if !strings.Contains(expr, "AND") {
			t.Errorf("expr = %v, want to contain AND", expr)
		}
		if len(ctx.AttrNames) == 0 {
			t.Error("attribute names is empty, want non-empty")
		}
		if len(ctx.AttrValues) != 2 {
			t.Errorf("expected 2 attribute values, got %d", len(ctx.AttrValues))
		}
	})

	t.Run("In", func(t *testing.T) {
		valueField := e.GetField[testItemForFieldsConditions, int]("value")
		condition := valueField.In(50, 100, 150)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "IN") {
			t.Errorf("expr = %v, want to contain IN", expr)
		}
		if len(ctx.AttrNames) == 0 {
			t.Error("attribute names is empty, want non-empty")
		}
		if len(ctx.AttrValues) != 3 {
			t.Errorf("expected 3 attribute values, got %d", len(ctx.AttrValues))
		}
	})
}

func TestLogicalOperators(t *testing.T) {
	t.Run("And", func(t *testing.T) {
		nameField := e.GetField[testItemForFieldsConditions, string]("name")
		valueField := e.GetField[testItemForFieldsConditions, int]("value")

		condition := e.And(
			nameField.Contains("test"),
			valueField.Gt(50),
		)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "AND") {
			t.Errorf("expr = %v, want to contain AND", expr)
		}
		if !strings.Contains(expr, "(") || !strings.Contains(expr, ")") {
			t.Errorf("expr = %v, want to contain parentheses", expr)
		}
		if len(ctx.AttrNames) < 2 {
			t.Errorf("expected at least 2 attribute names, got %d", len(ctx.AttrNames))
		}
		if len(ctx.AttrValues) < 2 {
			t.Errorf("expected at least 2 attribute values, got %d", len(ctx.AttrValues))
		}
	})

	t.Run("Or", func(t *testing.T) {
		nameField := e.GetField[testItemForFieldsConditions, string]("name")
		valueField := e.GetField[testItemForFieldsConditions, int]("value")

		condition := e.Or(
			nameField.Eq("test"),
			valueField.Le(50),
		)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "OR") {
			t.Errorf("expr = %v, want to contain OR", expr)
		}
		if !strings.Contains(expr, "(") || !strings.Contains(expr, ")") {
			t.Errorf("expr = %v, want to contain parentheses", expr)
		}
		if len(ctx.AttrNames) < 2 {
			t.Errorf("expected at least 2 attribute names, got %d", len(ctx.AttrNames))
		}
		if len(ctx.AttrValues) < 2 {
			t.Errorf("expected at least 2 attribute values, got %d", len(ctx.AttrValues))
		}
	})

	t.Run("Complex", func(t *testing.T) {
		nameField := e.GetField[testItemForFieldsConditions, string]("Name")
		valueField := e.GetField[testItemForFieldsConditions, int]("Value")

		condition := e.And(
			e.Or(
				nameField.Contains("test1"),
				nameField.Contains("test2"),
			),
			e.Or(
				valueField.Lt(50),
				valueField.Gt(100),
			),
		)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "AND") {
			t.Errorf("expr = %v, want to contain AND", expr)
		}
		if !strings.Contains(expr, "OR") {
			t.Errorf("expr = %v, want to contain OR", expr)
		}
		countParens := strings.Count(expr, "(")
		if countParens < 3 {
			t.Errorf("expr = %v, expected at least 3 opening parentheses, got %d", expr, countParens)
		}
		if len(ctx.AttrNames) < 2 {
			t.Errorf("expected at least 2 attribute names, got %d", len(ctx.AttrNames))
		}
		if len(ctx.AttrValues) < 4 {
			t.Errorf("expected at least 4 attribute values, got %d", len(ctx.AttrValues))
		}
	})

	t.Run("EmptyAnd", func(t *testing.T) {
		condition := e.And()

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if expr != "" {
			t.Errorf("expr = %v, want empty string", expr)
		}
		if len(ctx.AttrNames) != 0 {
			t.Error("attribute names is not empty, want empty")
		}
		if len(ctx.AttrValues) != 0 {
			t.Error("attribute values is not empty, want empty")
		}
	})

	t.Run("EmptyOr", func(t *testing.T) {
		condition := e.Or()

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if expr != "" {
			t.Errorf("expr = %v, want empty string", expr)
		}
		if len(ctx.AttrNames) != 0 {
			t.Error("attribute names is not empty, want empty")
		}
		if len(ctx.AttrValues) != 0 {
			t.Error("attribute values is not empty, want empty")
		}
	})
}

func TestErrorHandlingInConditions(t *testing.T) {
	t.Run("MarshalError", func(t *testing.T) {
		// Create a condition option that simulates a marshaling error
		condition := e.NewConditionOption(func(ctx *e.ExpressionContext) (string, error) {
			return "", fmt.Errorf("marshal error")
		})

		ctx := e.NewExpressionContext()
		_, err := condition.ConditionExpression(ctx)

		if err == nil {
			t.Error("ConditionExpression() error = nil, want error")
		}

		if !strings.Contains(err.Error(), "marshal error") {
			t.Errorf("expected error to contain 'marshal error', got: %v", err)
		}
	})
}

func TestMapFieldConditions(t *testing.T) {
	t.Run("ContainsKey", func(t *testing.T) {
		mapField := e.GetMapField[testItemForFieldsConditions, string, string]("Attributes")
		condition := mapField.ContainsKey("color")

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "attribute_exists") {
			t.Errorf("expr = %v, want to contain attribute_exists", expr)
		}
		if len(ctx.AttrNames) < 2 {
			t.Errorf("expected at least 2 attribute names, got %d", len(ctx.AttrNames))
		}
	})

	t.Run("KeyNotExists", func(t *testing.T) {
		mapField := e.GetMapField[testItemForFieldsConditions, string, string]("Attributes")
		condition := mapField.KeyNotExists("color")

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "attribute_not_exists") {
			t.Errorf("expr = %v, want to contain attribute_not_exists", expr)
		}
		if len(ctx.AttrNames) < 2 {
			t.Errorf("expected at least 2 attribute names, got %d", len(ctx.AttrNames))
		}
	})

	t.Run("GetMapKey", func(t *testing.T) {
		mapField := e.GetMapField[testItemForFieldsConditions, string, string]("Attributes")
		keyField := mapField.GetMapKey("color")

		// Test that the key field is properly created
		if keyField.FieldPath != "Attributes.color" {
			t.Errorf("FieldPath = %v, want Attributes.color", keyField.FieldPath)
		}
		if keyField.AttributeName != "attributes.color" {
			t.Errorf("AttributeName = %v, want attributes.color", keyField.AttributeName)
		}

		// Test using the key field in a condition
		condition := keyField.Eq("red")
		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "=") {
			t.Errorf("expr = %v, want to contain =", expr)
		}
	})

	t.Run("KeyEq", func(t *testing.T) {
		mapField := e.GetMapField[testItemForFieldsConditions, string, string]("Attributes")
		condition := mapField.KeyEq("color", "red")

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "=") {
			t.Errorf("expr = %v, want to contain =", expr)
		}
	})

	t.Run("KeyNe", func(t *testing.T) {
		mapField := e.GetMapField[testItemForFieldsConditions, string, string]("Attributes")
		condition := mapField.KeyNe("color", "red")

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "<>") {
			t.Errorf("expr = %v, want to contain <>", expr)
		}
	})

	t.Run("KeyLt", func(t *testing.T) {
		mapField := e.GetMapField[testItemForFieldsConditions, string, int]("Scores")
		condition := mapField.KeyLt("math", 80)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "<") {
			t.Errorf("expr = %v, want to contain <", expr)
		}
	})

	t.Run("MapSize", func(t *testing.T) {
		mapField := e.GetMapField[testItemForFieldsConditions, string, string]("Attributes")

		// Test Size() returns a valid SizeField
		sizeField := mapField.Size()
		if sizeField.FieldPath != "Attributes" {
			t.Errorf("FieldPath = %v, want Attributes", sizeField.FieldPath)
		}

		// Test IsEmpty() creates a valid condition
		condition := mapField.IsEmpty()
		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "size") {
			t.Errorf("expr = %v, want to contain size", expr)
		}
		if !strings.Contains(expr, "=") {
			t.Errorf("expr = %v, want to contain =", expr)
		}
		if !strings.Contains(expr, "0") {
			t.Errorf("expr = %v, want to contain 0", expr)
		}
	})

	t.Run("SameMapDifferentKeys", func(t *testing.T) {
		mapField := e.GetMapField[testItemForFieldsConditions, string, string]("Attributes")

		// Create conditions for different keys in the same map
		condition := e.And(mapField.ContainsKey("key1"), mapField.KeyNotExists("key2"))

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process conditions: %v", err)
		}

		// Current implementation creates 4 attribute names:
		// - Two for the map field references (one in each condition)
		// - Two for the key placeholders
		if len(ctx.AttrNames) != 4 {
			t.Errorf("Expected 4 attribute name placeholders, got %d: %v", len(ctx.AttrNames), ctx.AttrNames)
		}

		// Verify the attribute names contain the keys
		foundKey1 := false
		foundKey2 := false
		for _, v := range ctx.AttrNames {
			if v == "key1" {
				foundKey1 = true
			}
			if v == "key2" {
				foundKey2 = true
			}
		}

		if !foundKey1 || !foundKey2 {
			t.Errorf("Expected to find both key1 and key2 in attribute names, got: %v", ctx.AttrNames)
		}

		// The expression should contain both attribute_exists and attribute_not_exists
		if !strings.Contains(expr, "attribute_exists") {
			t.Errorf("Expected attribute_exists in expression, got: %s", expr)
		}

		if !strings.Contains(expr, "attribute_not_exists") {
			t.Errorf("Expected attribute_not_exists in expression, got: %s", expr)
		}
	})
}

func TestListFieldConditions(t *testing.T) {
	t.Run("Size", func(t *testing.T) {
		listField := e.GetListField[testItemForFieldsConditions, string]("List")

		// Test Size() returns a valid SizeField
		sizeField := listField.Size()
		if sizeField.FieldPath != "List" {
			t.Errorf("FieldPath = %v, want List", sizeField.FieldPath)
		}

		// Test Size() with a condition
		condition := listField.Size().Gt(3)
		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "size") {
			t.Errorf("expr = %v, want to contain size", expr)
		}
		if !strings.Contains(expr, ">") {
			t.Errorf("expr = %v, want to contain >", expr)
		}
	})

	t.Run("IsEmpty", func(t *testing.T) {
		listField := e.GetListField[testItemForFieldsConditions, string]("List")
		condition := listField.IsEmpty()

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "size") {
			t.Errorf("expr = %v, want to contain size", expr)
		}
		if !strings.Contains(expr, "=") {
			t.Errorf("expr = %v, want to contain =", expr)
		}
		if !strings.Contains(expr, "0") {
			t.Errorf("expr = %v, want to contain 0", expr)
		}
	})

	t.Run("GetIndex", func(t *testing.T) {
		listField := e.GetListField[testItemForFieldsConditions, string]("List")
		indexField := listField.GetIndex(2)

		// Test that the index field is properly created
		if indexField.FieldPath != "List[2]" {
			t.Errorf("FieldPath = %v, want List[2]", indexField.FieldPath)
		}
		if indexField.AttributeName != "List[2]" {
			t.Errorf("AttributeName = %v, want List[2]", indexField.AttributeName)
		}

		// Test using the index field in a condition
		condition := indexField.Eq("value")
		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "=") {
			t.Errorf("expr = %v, want to contain =", expr)
		}
	})

	t.Run("Contains", func(t *testing.T) {
		listField := e.GetListField[testItemForFieldsConditions, string]("List")
		condition := listField.Contains("item")

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "contains") {
			t.Errorf("expr = %v, want to contain contains", expr)
		}
	})
}

// TestConditionExpressionBuilders verifies condition expression builders
func TestConditionExpressionBuilders(t *testing.T) {
	// Field definitions
	stringField := e.GetField[testItemForFieldsConditions, string]("Name")
	intField := e.GetField[testItemForFieldsConditions, int]("Value")

	// Test simple equality condition
	t.Run("Eq", func(t *testing.T) {
		condition := stringField.Eq("Test Value")
		ctx := e.NewExpressionContext()

		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process Eq condition: %v", err)
		}

		if expr == "" {
			t.Fatal("Empty condition expression")
		}

		if len(ctx.AttrNames) == 0 {
			t.Error("Expected attribute names to be populated")
		}

		if len(ctx.AttrValues) == 0 {
			t.Error("Expected attribute values to be populated")
		}
	})

	// Test complex condition (AND)
	t.Run("And", func(t *testing.T) {
		condition := e.And(
			stringField.Contains("Test"),
			intField.Gt(10),
		)

		ctx := e.NewExpressionContext()

		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process And condition: %v", err)
		}

		if expr == "" {
			t.Fatal("Empty condition expression")
		}

		if len(ctx.AttrNames) == 0 {
			t.Error("Expected attribute names to be populated")
		}

		if len(ctx.AttrValues) == 0 {
			t.Error("Expected attribute values to be populated")
		}

		// Should have parentheses
		if expr[0] != '(' || expr[len(expr)-1] != ')' {
			t.Errorf("AND expression should be wrapped in parentheses: %s", expr)
		}
	})

	// Test complex condition (OR)
	t.Run("Or", func(t *testing.T) {
		condition := e.Or(
			stringField.HasPrefix("Test"),
			intField.Between(10, 20),
		)

		ctx := e.NewExpressionContext()

		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process Or condition: %v", err)
		}

		if expr == "" {
			t.Fatal("Empty condition expression")
		}

		if len(ctx.AttrNames) == 0 {
			t.Error("Expected attribute names to be populated")
		}

		if len(ctx.AttrValues) == 0 {
			t.Error("Expected attribute values to be populated")
		}
	})

	// Test complex nested condition
	t.Run("NestedCondition", func(t *testing.T) {
		condition := e.And(
			e.Or(
				stringField.Eq("Value1"),
				stringField.Eq("Value2"),
			),
			intField.Gt(5),
		)

		ctx := e.NewExpressionContext()

		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process nested condition: %v", err)
		}

		if expr == "" {
			t.Fatal("Empty condition expression")
		}

		if len(ctx.AttrNames) == 0 {
			t.Error("Expected attribute names to be populated")
		}

		if len(ctx.AttrValues) == 0 {
			t.Error("Expected attribute values to be populated")
		}
	})
}

// TestBuildConditionExpression tests the BuildConditionExpression function
func TestBuildConditionExpression(t *testing.T) {
	t.Run("SingleCondition", func(t *testing.T) {
		nameField := e.GetField[testItemForFieldsConditions, string]("Name")
		condition := nameField.Eq("test")

		ctx := e.NewExpressionContext()
		expr, err := e.BuildConditionExpression(ctx, []e.ConditionExpression{condition})
		if err != nil {
			t.Fatalf("Failed to process condition expression: %v", err)
		}

		if expr == "" {
			t.Fatal("Empty condition expression")
		}

		if !strings.Contains(expr, "=") {
			t.Errorf("Expected = operator in expression: %s", expr)
		}

		if len(ctx.AttrNames) == 0 {
			t.Error("Expected attribute names to be populated")
		}

		if len(ctx.AttrValues) == 0 {
			t.Error("Expected attribute values to be populated")
		}
	})

	t.Run("ComplexCondition", func(t *testing.T) {
		nameField := e.GetField[testItemForFieldsConditions, string]("Name")
		valueField := e.GetField[testItemForFieldsConditions, int]("Value")
		condition := e.And(
			nameField.Contains("test"),
			e.Or(
				valueField.Lt(10),
				valueField.Gt(100),
			),
		)

		ctx := e.NewExpressionContext()
		expr, err := e.BuildConditionExpression(ctx, []e.ConditionExpression{condition})
		if err != nil {
			t.Fatalf("Failed to process complex condition: %v", err)
		}

		if expr == "" {
			t.Fatal("Empty condition expression")
		}

		if !strings.Contains(expr, "contains") {
			t.Errorf("Expected contains function in expression: %s", expr)
		}

		if !strings.Contains(expr, "AND") {
			t.Errorf("Expected AND operator in expression: %s", expr)
		}

		if !strings.Contains(expr, "OR") {
			t.Errorf("Expected OR operator in expression: %s", expr)
		}

		if len(ctx.AttrNames) == 0 {
			t.Error("Expected attribute names to be populated")
		}

		if len(ctx.AttrValues) == 0 {
			t.Error("Expected attribute values to be populated")
		}
	})
}

// TestConditionExpression tests condition expression chaining
func TestConditionExpression(t *testing.T) {
	// Test simple equality condition
	t.Run("EqualsCondition", func(t *testing.T) {
		nameField := e.GetField[testItemForFieldsConditions, string]("Name")
		condition := nameField.Eq("test-value")

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process equals condition: %v", err)
		}

		if expr == "" {
			t.Fatal("Empty condition expression")
		}

		if !strings.Contains(expr, "=") {
			t.Errorf("Expected = operator, got: %s", expr)
		}

		if len(ctx.AttrNames) == 0 {
			t.Error("Expected non-empty attribute names")
		}

		if len(ctx.AttrValues) == 0 {
			t.Error("Expected non-empty attribute values")
		}
	})
}

// TestStringSetConditions tests all the conditions for StringSetField
func TestStringSetConditions(t *testing.T) {
	t.Run("Contains", func(t *testing.T) {
		tagsField := e.GetStringSetField[testItemForFieldsConditions]("Tags")
		condition := tagsField.Contains("tag1")

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "contains") {
			t.Errorf("expr = %v, want to contain contains", expr)
		}
		if len(ctx.AttrNames) == 0 {
			t.Error("attribute names is empty, want non-empty")
		}
		if len(ctx.AttrValues) == 0 {
			t.Error("attribute values is empty, want non-empty")
		}

		// Verify the value is a string
		for _, v := range ctx.AttrValues {
			if sv, ok := v.(*types.AttributeValueMemberS); ok {
				if sv.Value != "tag1" {
					t.Errorf("Expected value 'tag1', got '%s'", sv.Value)
				}
			} else {
				t.Errorf("Expected string value, got %T", v)
			}
		}
	})

	t.Run("ContainsAll", func(t *testing.T) {
		tagsField := e.GetStringSetField[testItemForFieldsConditions]("Tags")
		condition := tagsField.ContainsAll([]string{"tag1", "tag2"})

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "AND") {
			t.Errorf("expr = %v, want to contain AND", expr)
		}
		if !strings.Contains(expr, "contains") {
			t.Errorf("expr = %v, want to contain contains", expr)
		}
		if len(ctx.AttrNames) == 0 {
			t.Error("attribute names is empty, want non-empty")
		}
		// Should have multiple values (one for each tag)
		if len(ctx.AttrValues) < 2 {
			t.Errorf("Expected at least 2 attribute values, got %d", len(ctx.AttrValues))
		}
	})

	t.Run("ContainsAll_EmptyList", func(t *testing.T) {
		tagsField := e.GetStringSetField[testItemForFieldsConditions]("Tags")
		condition := tagsField.ContainsAll([]string{})

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		// Empty list should result in a "true" condition
		if expr != "true" {
			t.Errorf("expr = %v, want 'true'", expr)
		}
		// No attributes needed for a constant condition
		if len(ctx.AttrValues) != 0 {
			t.Errorf("Expected 0 attribute values, got %d", len(ctx.AttrValues))
		}
	})

	t.Run("ContainsAny", func(t *testing.T) {
		tagsField := e.GetStringSetField[testItemForFieldsConditions]("Tags")
		condition := tagsField.ContainsAny([]string{"tag1", "tag2"})

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "OR") {
			t.Errorf("expr = %v, want to contain OR", expr)
		}
		if !strings.Contains(expr, "contains") {
			t.Errorf("expr = %v, want to contain contains", expr)
		}
		if len(ctx.AttrNames) == 0 {
			t.Error("attribute names is empty, want non-empty")
		}
		// Should have multiple values (one for each tag)
		if len(ctx.AttrValues) < 2 {
			t.Errorf("Expected at least 2 attribute values, got %d", len(ctx.AttrValues))
		}
	})

	t.Run("ContainsAny_EmptyList", func(t *testing.T) {
		tagsField := e.GetStringSetField[testItemForFieldsConditions]("Tags")
		condition := tagsField.ContainsAny([]string{})

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		// Empty list should result in a "false" condition
		if expr != "false" {
			t.Errorf("expr = %v, want 'false'", expr)
		}
		// No attributes needed for a constant condition
		if len(ctx.AttrValues) != 0 {
			t.Errorf("Expected 0 attribute values, got %d", len(ctx.AttrValues))
		}
	})

	t.Run("Size", func(t *testing.T) {
		tagsField := e.GetStringSetField[testItemForFieldsConditions]("Tags")
		sizeField := tagsField.Size()

		// Verify the size field is correctly created
		if sizeField.FieldPath != "Tags" {
			t.Errorf("FieldPath = %v, want Tags", sizeField.FieldPath)
		}
		if sizeField.AttributeName != "tags" {
			t.Errorf("AttributeName = %v, want tags", sizeField.AttributeName)
		}

		// Test the size field with a condition
		condition := sizeField.Eq(3)
		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "=") {
			t.Errorf("expr = %v, want to contain =", expr)
		}
		if !strings.Contains(expr, "size") {
			t.Errorf("expr = %v, want to contain size", expr)
		}
	})

	t.Run("IsEmpty", func(t *testing.T) {
		tagsField := e.GetStringSetField[testItemForFieldsConditions]("Tags")
		condition := tagsField.IsEmpty()

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "size") {
			t.Errorf("expr = %v, want to contain size", expr)
		}
		if !strings.Contains(expr, "=") {
			t.Errorf("expr = %v, want to contain =", expr)
		}
		if !strings.Contains(expr, "0") {
			t.Errorf("expr = %v, want to contain 0", expr)
		}
	})
}

// TestNumberSetConditions tests all the conditions for NumberSetField
func TestNumberSetConditions(t *testing.T) {
	t.Run("Contains", func(t *testing.T) {
		numbersField := e.GetNumberSetField[testItemForFieldsConditions]("Numbers")

		// Test with integer
		condition := numbersField.Contains(42)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "contains") {
			t.Errorf("expr = %v, want to contain contains", expr)
		}
		if len(ctx.AttrNames) == 0 {
			t.Error("attribute names is empty, want non-empty")
		}
		if len(ctx.AttrValues) == 0 {
			t.Error("attribute values is empty, want non-empty")
		}

		// Verify the value is a number
		for _, v := range ctx.AttrValues {
			if nv, ok := v.(*types.AttributeValueMemberN); ok {
				if nv.Value != "42" {
					t.Errorf("Expected value '42', got '%s'", nv.Value)
				}
			} else {
				t.Errorf("Expected number value, got %T", v)
			}
		}

		// Test with float
		floatCtx := e.NewExpressionContext()
		floatCondition := numbersField.Contains(3.14)
		floatExpr, err := floatCondition.ConditionExpression(floatCtx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(floatExpr, "contains") {
			t.Errorf("expr = %v, want to contain contains", floatExpr)
		}

		// Verify the value is correctly formatted
		for _, v := range floatCtx.AttrValues {
			if nv, ok := v.(*types.AttributeValueMemberN); ok {
				if nv.Value != "3.14" {
					t.Errorf("Expected value '3.14', got '%s'", nv.Value)
				}
			}
		}
	})

	t.Run("Size", func(t *testing.T) {
		numbersField := e.GetNumberSetField[testItemForFieldsConditions]("Numbers")
		sizeField := numbersField.Size()

		// Verify the size field is correctly created
		if sizeField.FieldPath != "Numbers" {
			t.Errorf("FieldPath = %v, want Numbers", sizeField.FieldPath)
		}
		if sizeField.AttributeName != "numbers" {
			t.Errorf("AttributeName = %v, want numbers", sizeField.AttributeName)
		}

		// Test the size field with a condition
		condition := sizeField.Gt(5)
		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, ">") {
			t.Errorf("expr = %v, want to contain >", expr)
		}
		if !strings.Contains(expr, "size") {
			t.Errorf("expr = %v, want to contain size", expr)
		}
	})

	t.Run("IsEmpty", func(t *testing.T) {
		numbersField := e.GetNumberSetField[testItemForFieldsConditions]("Numbers")
		condition := numbersField.IsEmpty()

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "size") {
			t.Errorf("expr = %v, want to contain size", expr)
		}
		if !strings.Contains(expr, "=") {
			t.Errorf("expr = %v, want to contain =", expr)
		}
		if !strings.Contains(expr, "0") {
			t.Errorf("expr = %v, want to contain 0", expr)
		}
	})
}

// TestSizeFieldConditions tests all the conditions for SizeField
func TestSizeFieldConditions(t *testing.T) {
	t.Run("Eq", func(t *testing.T) {
		stringSetField := e.GetStringSetField[testItemForFieldsConditions]("Tags")
		sizeField := stringSetField.Size()
		condition := sizeField.Eq(5)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "size(") {
			t.Errorf("expr = %v, want to contain size(", expr)
		}
		if !strings.Contains(expr, "= :") {
			t.Errorf("expr = %v, want to contain = :", expr)
		}
	})

	t.Run("Gt", func(t *testing.T) {
		listField := e.GetListField[testItemForFieldsConditions, string]("List")
		sizeField := listField.Size()
		condition := sizeField.Gt(10)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "size(") {
			t.Errorf("expr = %v, want to contain size(", expr)
		}
		if !strings.Contains(expr, "> :") {
			t.Errorf("expr = %v, want to contain > :", expr)
		}
	})

	t.Run("Between", func(t *testing.T) {
		mapField := e.GetMapField[testItemForFieldsConditions, string, string]("Attributes")
		sizeField := mapField.Size()
		condition := sizeField.Between(5, 10)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "size(") {
			t.Errorf("expr = %v, want to contain size(", expr)
		}
		if !strings.Contains(expr, "BETWEEN") {
			t.Errorf("expr = %v, want to contain BETWEEN", expr)
		}
		// Should have two value placeholders
		if strings.Count(expr, ":val_") != 2 {
			t.Errorf("expr = %v, want 2 value placeholders", expr)
		}
	})

	t.Run("VerifyExpressionFormat", func(t *testing.T) {
		// Verify that size() wraps the attribute placeholder correctly
		numberSetField := e.GetNumberSetField[testItemForFieldsConditions]("Numbers")
		sizeField := numberSetField.Size()
		condition := sizeField.Lt(3)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}

		// The expression should be like: size(#n0_0) < :val_Numbers_1
		// where #n0_0 maps to "numbers" in AttrNames
		if !strings.HasPrefix(expr, "size(#n") {
			t.Errorf("expr = %v, want to start with size(#n", expr)
		}

		// Verify the attribute name mapping
		var foundNumbersMapping bool
		for placeholder, name := range ctx.AttrNames {
			if name == "numbers" {
				foundNumbersMapping = true
				if !strings.Contains(expr, fmt.Sprintf("size(%s)", placeholder)) {
					t.Errorf("expr = %v, want to contain size(%s)", expr, placeholder)
				}
			}
		}
		if !foundNumbersMapping {
			t.Errorf("AttrNames = %v, want to contain mapping to 'numbers'", ctx.AttrNames)
		}
	})
}

// TestBinarySetConditions tests all the conditions for BinarySetField
func TestBinarySetConditions(t *testing.T) {
	t.Run("Size", func(t *testing.T) {
		binaryField := e.GetBinarySetField[testItemForFieldsConditions]("BinaryData")
		sizeField := binaryField.Size()

		// Verify the size field is correctly created
		if sizeField.FieldPath != "BinaryData" {
			t.Errorf("FieldPath = %v, want BinaryData", sizeField.FieldPath)
		}
		if sizeField.AttributeName != "BinaryData" {
			t.Errorf("AttributeName = %v, want BinaryData", sizeField.AttributeName)
		}

		// Test the size field with a condition
		condition := sizeField.Eq(10)
		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "=") {
			t.Errorf("expr = %v, want to contain =", expr)
		}
		if !strings.Contains(expr, "size") {
			t.Errorf("expr = %v, want to contain size", expr)
		}
	})

	t.Run("IsEmpty", func(t *testing.T) {
		binaryField := e.GetBinarySetField[testItemForFieldsConditions]("BinaryData")
		condition := binaryField.IsEmpty()

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "size") {
			t.Errorf("expr = %v, want to contain size", expr)
		}
		if !strings.Contains(expr, "=") {
			t.Errorf("expr = %v, want to contain =", expr)
		}
		if !strings.Contains(expr, "0") {
			t.Errorf("expr = %v, want to contain 0", expr)
		}
	})
}

// TestComplexSetConditions tests complex conditions combining multiple set field conditions
func TestComplexSetConditions(t *testing.T) {
	t.Run("CombinedStringSetConditions", func(t *testing.T) {
		tagsField := e.GetStringSetField[testItemForFieldsConditions]("Tags")

		// Create a complex condition combining multiple string set conditions
		condition := e.And(
			tagsField.Contains("tag1"),
			e.Or(
				tagsField.Size().Gt(3),
				tagsField.ContainsAny([]string{"tag2", "tag3"}),
			),
		)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}

		// Should have AND, OR, contains, and size in the expression
		if !strings.Contains(expr, "AND") {
			t.Errorf("expr = %v, want to contain AND", expr)
		}
		if !strings.Contains(expr, "OR") {
			t.Errorf("expr = %v, want to contain OR", expr)
		}
		if !strings.Contains(expr, "contains") {
			t.Errorf("expr = %v, want to contain contains", expr)
		}
		if !strings.Contains(expr, "size") {
			t.Errorf("expr = %v, want to contain size", expr)
		}

		// Should have multiple attribute values for each condition
		if len(ctx.AttrValues) < 3 {
			t.Errorf("Expected at least 3 attribute values, got %d", len(ctx.AttrValues))
		}
	})

	t.Run("MixedSetFieldConditions", func(t *testing.T) {
		tagsField := e.GetStringSetField[testItemForFieldsConditions]("Tags")
		numbersField := e.GetNumberSetField[testItemForFieldsConditions]("Numbers")

		// Create a condition combining different types of set fields
		condition := e.Or(
			tagsField.Contains("tag1"),
			numbersField.Contains(42),
			e.And(tagsField.IsEmpty(), numbersField.Size().Lt(5)),
		)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}

		// Should have OR, AND, contains, and size in the expression
		if !strings.Contains(expr, "OR") {
			t.Errorf("expr = %v, want to contain OR", expr)
		}
		if !strings.Contains(expr, "AND") {
			t.Errorf("expr = %v, want to contain AND", expr)
		}
		if !strings.Contains(expr, "contains") {
			t.Errorf("expr = %v, want to contain contains", expr)
		}
		if !strings.Contains(expr, "size") {
			t.Errorf("expr = %v, want to contain size", expr)
		}

		// Should have attribute name/value entries for all conditions
		if len(ctx.AttrNames) < 2 {
			t.Errorf("Expected at least 2 attribute names, got %d", len(ctx.AttrNames))
		}
		if len(ctx.AttrValues) < 2 {
			t.Errorf("Expected at least 2 attribute values, got %d", len(ctx.AttrValues))
		}
	})
}

// TestConditionErrorHandling tests error handling in set field conditions
func TestConditionErrorHandling(t *testing.T) {
	t.Run("ErrorInContainsAll", func(t *testing.T) {
		// Create a custom condition option that will fail when used in ContainsAll
		badCondition := e.NewConditionOption(func(ctx *e.ExpressionContext) (string, error) {
			return "", fmt.Errorf("test error")
		})

		// Use the error condition
		condition := e.And(badCondition)

		ctx := e.NewExpressionContext()
		_, err := condition.ConditionExpression(ctx)

		// Should propagate the error
		if err == nil {
			t.Error("Expected error, got nil")
		}
		if !strings.Contains(err.Error(), "test error") {
			t.Errorf("Expected error to contain 'test error', got: %v", err)
		}
	})
}

// TestPlaceholderUniqueness tests that placeholders are unique for multiple conditions on the same field
func TestPlaceholderUniqueness(t *testing.T) {
	t.Run("SameFieldMultipleConditions", func(t *testing.T) {
		nameField := e.GetField[testItemForFieldsConditions, string]("Name")

		// Create two conditions using the same field
		condition := e.And(nameField.Eq("value1"), nameField.Contains("value2"))

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process conditions: %v", err)
		}

		// Current implementation creates separate attribute names for each field reference
		// even if it's the same field
		if len(ctx.AttrNames) != 2 {
			t.Errorf("Expected 2 attribute name placeholders, got %d: %v", len(ctx.AttrNames), ctx.AttrNames)
		}

		if len(ctx.AttrValues) != 2 {
			t.Errorf("Expected 2 attribute value placeholders, got %d: %v", len(ctx.AttrValues), ctx.AttrValues)
		}

		// The expression should contain both field placeholders
		if !strings.Contains(expr, "AND") {
			t.Errorf("Expected AND in expression, got: %s", expr)
		}
	})
}

// TestMapFieldPlaceholders specifically tests map field placeholder handling
func TestMapFieldPlaceholders(t *testing.T) {
	t.Run("SameMapDifferentKeys", func(t *testing.T) {
		mapField := e.GetMapField[testItemForFieldsConditions, string, string]("Attributes")

		// Create conditions for different keys in the same map
		condition := e.And(mapField.ContainsKey("key1"), mapField.KeyNotExists("key2"))

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process conditions: %v", err)
		}

		// Current implementation creates 4 attribute names:
		// - Two for the map field references (one in each condition)
		// - Two for the key placeholders
		if len(ctx.AttrNames) != 4 {
			t.Errorf("Expected 4 attribute name placeholders, got %d: %v", len(ctx.AttrNames), ctx.AttrNames)
		}

		// Verify the attribute names contain the keys
		foundKey1 := false
		foundKey2 := false
		foundAttributesName := false

		for _, v := range ctx.AttrNames {
			switch v {
			case "key1":
				foundKey1 = true
			case "key2":
				foundKey2 = true
			case "attributes":
				foundAttributesName = true
			}
		}

		if !foundKey1 || !foundKey2 {
			t.Errorf("Expected to find both key1 and key2 in attribute names, got: %v", ctx.AttrNames)
		}

		if !foundAttributesName {
			t.Errorf("Expected to find 'attributes' in attribute names, got: %v", ctx.AttrNames)
		}

		// The expression should contain both attribute_exists and attribute_not_exists
		if !strings.Contains(expr, "attribute_exists") {
			t.Errorf("Expected attribute_exists in expression, got: %s", expr)
		}

		if !strings.Contains(expr, "attribute_not_exists") {
			t.Errorf("Expected attribute_not_exists in expression, got: %s", expr)
		}
	})

	t.Run("SameMapSameKey", func(t *testing.T) {
		mapField := e.GetMapField[testItemForFieldsConditions, string, string]("Attributes")
		keyField := mapField.GetMapKey("color")

		// Create conditions for the same key using different operations
		condition := e.Or(
			keyField.Eq("red"),
			keyField.Ne("blue"),
		)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process conditions: %v", err)
		}

		// Should handle the path efficiently - attribute names should be reused
		// There should be 1 or 2 placeholders for the field path (depending on implementation)
		// and 2 value placeholders for the comparison values
		if len(ctx.AttrValues) != 2 {
			t.Errorf("Expected 2 attribute value placeholders, got %d: %v", len(ctx.AttrValues), ctx.AttrValues)
		}

		// The expression should contain both = and <>
		if !strings.Contains(expr, "=") {
			t.Errorf("Expected = in expression, got: %s", expr)
		}

		if !strings.Contains(expr, "<>") {
			t.Errorf("Expected <> in expression, got: %s", expr)
		}
	})

	t.Run("KeyExistsAndValue", func(t *testing.T) {
		mapField := e.GetMapField[testItemForFieldsConditions, string, string]("Attributes")

		// Create a complex condition that checks both that a key exists and has a value
		condition := e.And(
			mapField.ContainsKey("color"),
			mapField.KeyEq("color", "red"),
		)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process conditions: %v", err)
		}

		// The expression should have both attribute_exists and a value condition
		if !strings.Contains(expr, "attribute_exists") {
			t.Errorf("Expected attribute_exists in expression, got: %s", expr)
		}

		if !strings.Contains(expr, "=") {
			t.Errorf("Expected = in expression, got: %s", expr)
		}

		// Verify that the key name appears in attribute names
		foundColor := false
		for _, v := range ctx.AttrNames {
			if v == "color" {
				foundColor = true
				break
			}
		}

		if !foundColor {
			t.Errorf("Expected to find 'color' in attribute names, got: %v", ctx.AttrNames)
		}

		// Verify we have at least one value placeholder for "red"
		foundRed := false
		for _, v := range ctx.AttrValues {
			if sv, ok := v.(*types.AttributeValueMemberS); ok {
				if sv.Value == "red" {
					foundRed = true
					break
				}
			}
		}

		if !foundRed {
			t.Errorf("Expected to find 'red' in attribute values, got: %v", ctx.AttrValues)
		}
	})
}

// TestComplexPlaceholderHandling tests complex nested conditions with the same fields
func TestComplexPlaceholderHandling(t *testing.T) {
	t.Run("NestedConditionsOnSameField", func(t *testing.T) {
		nameField := e.GetField[testItemForFieldsConditions, string]("Name")
		valueField := e.GetField[testItemForFieldsConditions, int]("Value")

		// Create a complex nested condition with same fields used multiple times
		condition := e.And(
			e.Or(
				nameField.Eq("name1"),
				nameField.Contains("name2"),
			),
			e.Or(
				valueField.Lt(10),
				valueField.Gt(100),
				valueField.Between(40, 60),
			),
		)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process conditions: %v", err)
		}

		// Current implementation creates separate attribute names for each field reference:
		// - 2 for nameField (one in each condition)
		// - 3 for valueField (one in each condition)
		expectedAttrNames := 5
		if len(ctx.AttrNames) != expectedAttrNames {
			t.Errorf("Expected %d attribute name placeholders, got %d: %v", expectedAttrNames, len(ctx.AttrNames), ctx.AttrNames)
		}

		// Current implementation creates separate attribute values:
		// - 2 for nameField conditions
		// - 1 for Lt, 1 for Gt, 2 for Between
		expectedAttrValues := 6
		if len(ctx.AttrValues) != expectedAttrValues {
			t.Errorf("Expected %d attribute value placeholders, got %d: %v", expectedAttrValues, len(ctx.AttrValues), ctx.AttrValues)
		}

		// Expression should contain AND, OR, =, contains, <, >, BETWEEN
		if !strings.Contains(expr, "AND") {
			t.Errorf("Expected AND in expression, got: %s", expr)
		}

		if !strings.Contains(expr, "OR") {
			t.Errorf("Expected OR in expression, got: %s", expr)
		}

		if !strings.Contains(expr, "=") {
			t.Errorf("Expected = in expression, got: %s", expr)
		}

		if !strings.Contains(expr, "contains") {
			t.Errorf("Expected contains in expression, got: %s", expr)
		}

		if !strings.Contains(expr, "<") {
			t.Errorf("Expected < in expression, got: %s", expr)
		}

		if !strings.Contains(expr, ">") {
			t.Errorf("Expected > in expression, got: %s", expr)
		}

		if !strings.Contains(expr, "BETWEEN") {
			t.Errorf("Expected BETWEEN in expression, got: %s", expr)
		}
	})

	t.Run("MultipleMapOperations", func(t *testing.T) {
		mapField := e.GetMapField[testItemForFieldsConditions, string, string]("Attributes")

		// Create a complex condition combining multiple map operations
		condition := e.Or(
			mapField.ContainsKey("color"),
			mapField.KeyEq("size", "large"),
			e.And(
				mapField.KeyEq("type", "furniture"),
				mapField.KeyNotExists("discount"),
			),
		)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process conditions: %v", err)
		}

		// Verify the expression contains all the operations
		if !strings.Contains(expr, "attribute_exists") {
			t.Errorf("Expected attribute_exists in expression, got: %s", expr)
		}

		if !strings.Contains(expr, "attribute_not_exists") {
			t.Errorf("Expected attribute_not_exists in expression, got: %s", expr)
		}

		if !strings.Contains(expr, "=") {
			t.Errorf("Expected = in expression, got: %s", expr)
		}

		// Verify attribute names contain all the keys
		foundColor := false
		foundSize := false
		foundType := false
		foundDiscount := false

		for _, v := range ctx.AttrNames {
			switch v {
			case "color":
				foundColor = true
			case "size":
				foundSize = true
			case "type":
				foundType = true
			case "discount":
				foundDiscount = true
			}
		}

		if !foundColor || !foundSize || !foundType || !foundDiscount {
			t.Errorf("Missing some expected keys in attribute names, got: %v", ctx.AttrNames)
		}

		// Verify attribute values contain the expected string values
		foundLarge := false
		foundFurniture := false

		for _, v := range ctx.AttrValues {
			if sv, ok := v.(*types.AttributeValueMemberS); ok {
				switch sv.Value {
				case "large":
					foundLarge = true
				case "furniture":
					foundFurniture = true
				}
			}
		}

		if !foundLarge || !foundFurniture {
			t.Errorf("Missing some expected values in attribute values, got: %v", ctx.AttrValues)
		}
	})
}

// TestMapFieldDifferentMaps tests conditions on different map fields
func TestMapFieldDifferentMaps(t *testing.T) {
	t.Run("TwoMapsTwoKeys", func(t *testing.T) {
		// Create two different map fields
		attrsField := e.GetMapField[testItemForFieldsConditions, string, string]("Attributes")
		metaField := e.GetMapField[testItemForFieldsConditions, string, string]("Metadata")

		// Create conditions using both maps
		condition := e.And(attrsField.ContainsKey("color"), metaField.KeyEq("version", "1.0"))

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process conditions: %v", err)
		}

		// Verify the expression contains both operations
		if !strings.Contains(expr, "attribute_exists") {
			t.Errorf("Expected attribute_exists in expression, got: %s", expr)
		}

		if !strings.Contains(expr, "=") {
			t.Errorf("Expected = in expression, got: %s", expr)
		}

		// Verify the keys are in the attribute names (case-insensitively)
		foundColor := false
		foundVersion := false
		foundAttributes := false
		foundMetadata := false

		for _, v := range ctx.AttrNames {
			lv := strings.ToLower(v)
			switch lv {
			case "color":
				foundColor = true
			case "version":
				foundVersion = true
			case "attributes":
				foundAttributes = true
			case "metadata":
				foundMetadata = true
			}
		}

		if !foundColor {
			t.Error("Expected 'color' in attribute names, not found")
		}

		if !foundVersion {
			t.Error("Expected 'version' in attribute names, not found")
		}

		if !foundAttributes {
			t.Error("Expected 'attributes' in attribute names, not found")
		}

		if !foundMetadata {
			t.Error("Expected 'metadata' in attribute names, not found")
		}
	})
}

// TestMixedConditionTypes tests mixing different types of conditions
func TestMixedConditionTypes(t *testing.T) {
	t.Run("MixFieldAndMapConditions", func(t *testing.T) {
		// Create fields of different types
		nameField := e.GetField[testItemForFieldsConditions, string]("Name")
		mapField := e.GetMapField[testItemForFieldsConditions, string, string]("Attributes")
		listField := e.GetListField[testItemForFieldsConditions, string]("Tags")

		// Create a mixed condition with different types
		condition := e.And(
			nameField.Contains("test"),
			mapField.ContainsKey("color"),
			listField.Contains("tag1"),
		)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process conditions: %v", err)
		}

		// The expression should contain multiple contains and attribute_exists
		containsCount := strings.Count(expr, "contains")
		if containsCount != 2 {
			t.Errorf("Expected 'contains' to appear 2 times, got %d times in: %s", containsCount, expr)
		}

		if !strings.Contains(expr, "attribute_exists") {
			t.Errorf("Expected attribute_exists in expression, got: %s", expr)
		}

		// Should have different placeholders for different fields
		if len(ctx.AttrNames) < 3 {
			t.Errorf("Expected at least 3 attribute name placeholders, got %d: %v", len(ctx.AttrNames), ctx.AttrNames)
		}
	})
}

// TestDynamoDBSpecCompliance tests that generated expressions comply with DynamoDB specs
func TestDynamoDBSpecCompliance(t *testing.T) {
	t.Run("PlaceholderFormat", func(t *testing.T) {
		// Create a complex condition that will use many placeholders
		nameField := e.GetField[testItemForFieldsConditions, string]("Name")
		valueField := e.GetField[testItemForFieldsConditions, int]("Value")
		mapField := e.GetMapField[testItemForFieldsConditions, string, string]("Attributes")

		condition := e.And(
			nameField.Contains("test"),
			valueField.Between(1, 100),
			mapField.ContainsKey("color"),
			mapField.KeyEq("size", "large"),
		)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process conditions: %v", err)
		}

		// All attribute name placeholders should start with #
		for k := range ctx.AttrNames {
			if !strings.HasPrefix(k, "#") {
				t.Errorf("Attribute name placeholder does not start with #: %s", k)
			}
		}

		// All attribute value placeholders should start with :
		for k := range ctx.AttrValues {
			if !strings.HasPrefix(k, ":") {
				t.Errorf("Attribute value placeholder does not start with :: %s", k)
			}
		}

		// Expression should use the placeholders
		for k := range ctx.AttrNames {
			if !strings.Contains(expr, k) {
				t.Errorf("Expression does not contain attribute name placeholder %s: %s", k, expr)
			}
		}

		for k := range ctx.AttrValues {
			if !strings.Contains(expr, k) {
				t.Errorf("Expression does not contain attribute value placeholder %s: %s", k, expr)
			}
		}
	})

	t.Run("UniqueValuePlaceholders", func(t *testing.T) {
		// Create a field where we'll test the same value used multiple times
		valueField := e.GetField[testItemForFieldsConditions, int]("Value")

		// Create conditions that use the same value
		condition := e.Or(
			valueField.Eq(42),
			valueField.Ge(42),
		)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process conditions: %v", err)
		}

		// Even though we use the same value, we should get two different placeholders
		// to comply with DynamoDB's expectations
		if len(ctx.AttrValues) != 2 {
			t.Errorf("Expected 2 attribute value placeholders, got %d: %v", len(ctx.AttrValues), ctx.AttrValues)
		}

		// Both placeholders should contain the same value
		values := make([]string, 0, len(ctx.AttrValues))
		for _, v := range ctx.AttrValues {
			if nv, ok := v.(*types.AttributeValueMemberN); ok {
				values = append(values, nv.Value)
			}
		}

		if len(values) != 2 || values[0] != "42" || values[1] != "42" {
			t.Errorf("Expected two '42' values, got: %v", values)
		}

		// Check that the expression contains both placeholders
		placeholders := make([]string, 0, len(ctx.AttrValues))
		for k := range ctx.AttrValues {
			placeholders = append(placeholders, k)
		}

		for _, p := range placeholders {
			if !strings.Contains(expr, p) {
				t.Errorf("Expression does not contain placeholder %s: %s", p, expr)
			}
		}
	})
}

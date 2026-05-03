// Package expr provides tests for expressions
package expr_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	e "github.com/radkawar/ddb/pkg/dynamodb/expr"
)

func TestExpressionBuilder(t *testing.T) {
	t.Run("GetAttributePath", func(t *testing.T) {
		fieldInfo := e.FieldInfo{
			FieldPath:     "Name",
			AttributeName: "name",
		}
		eb := e.ExpressionBuilder{FieldInfo: fieldInfo}
		ctx := e.NewExpressionContext()

		path := eb.GetAttributePath(ctx, 0)

		if !strings.HasPrefix(path, "#n0") {
			t.Errorf("GetAttributePath() = %v, want to have prefix #n0", path)
		}

		found := false
		for _, v := range ctx.AttrNames {
			if v == "name" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("AttrNames does not contain 'name', got %v", ctx.AttrNames)
		}
	})

	t.Run("GetValuePlaceholder", func(t *testing.T) {
		fieldInfo := e.FieldInfo{
			FieldPath:     "Name",
			AttributeName: "name",
		}
		eb := e.ExpressionBuilder{FieldInfo: fieldInfo}
		ctx := e.NewExpressionContext()

		placeholder := eb.GetValuePlaceholder(ctx)
		if !strings.HasPrefix(placeholder, ":") {
			t.Errorf("GetValuePlaceholder() = %v, want prefix :", placeholder)
		}

		// Test second call gets a different placeholder (incremented counter)
		placeholder2 := eb.GetValuePlaceholder(ctx)
		if !strings.HasPrefix(placeholder2, ":") {
			t.Errorf("GetValuePlaceholder() = %v, want prefix :", placeholder2)
		}
		if placeholder == placeholder2 {
			t.Errorf("GetValuePlaceholder() called twice returned same value: %v", placeholder)
		}
	})
}

func TestMarshalValue(t *testing.T) {
	t.Run("MarshalValue with string", func(t *testing.T) {
		val := "test-string"
		av, err := e.MarshalValue(val)
		if err != nil {
			t.Errorf("MarshalValue() error = %v, want nil", err)
		}

		if _, ok := av.(*types.AttributeValueMemberS); !ok {
			t.Errorf("MarshalValue() type = %T, want *types.AttributeValueMemberS", av)
		}
	})

	t.Run("MarshalValue with number", func(t *testing.T) {
		val := 123
		av, err := e.MarshalValue(val)
		if err != nil {
			t.Errorf("MarshalValue() error = %v, want nil", err)
		}

		if _, ok := av.(*types.AttributeValueMemberN); !ok {
			t.Errorf("MarshalValue() type = %T, want *types.AttributeValueMemberN", av)
		}
	})

	t.Run("MarshalValueWithError", func(t *testing.T) {
		val := "test-string"
		fieldPath := "name"
		av, err := e.MarshalValueWithError(val, fieldPath)
		if err != nil {
			t.Errorf("MarshalValueWithError() error = %v, want nil", err)
		}

		if _, ok := av.(*types.AttributeValueMemberS); !ok {
			t.Errorf("MarshalValueWithError() type = %T, want *types.AttributeValueMemberS", av)
		}
	})

	// t.Run("AddAttributeToContext", func(t *testing.T) {
	// 	ctx := e.NewExpressionContext()
	// 	placeholder := ":val1"
	// 	val := &types.AttributeValueMemberS{Value: "test-value"}

	// 	e.AddAttributeToContext(ctx, placeholder, val)

	// 	if _, exists := ctx.AttrValues[placeholder]; !exists {
	// 		t.Errorf("AddAttributeToContext() did not add attribute to context")
	// 	}

	// 	if ctx.AttrValues[placeholder] != val {
	// 		t.Errorf("AddAttributeToContext() = %v, want %v", ctx.AttrValues[placeholder], val)
	// 	}
	// })
}

func TestSetValues(t *testing.T) {
	t.Run("CreateStringSetValue", func(t *testing.T) {
		vals := []string{"a", "b", "c"}
		av := e.CreateStringSetValue(vals)

		if ssAv, ok := av.(*types.AttributeValueMemberSS); ok {
			if len(ssAv.Value) != len(vals) {
				t.Errorf("CreateStringSetValue() length = %v, want %v", len(ssAv.Value), len(vals))
			}
			for i, v := range vals {
				if i < len(ssAv.Value) && ssAv.Value[i] != v {
					t.Errorf("CreateStringSetValue() value at %d = %v, want %v", i, ssAv.Value[i], v)
				}
			}
		} else {
			t.Errorf("CreateStringSetValue() type = %T, want *types.AttributeValueMemberSS", av)
		}
	})

	t.Run("CreateNumberSetValue", func(t *testing.T) {
		vals := []any{1, 2.5, 3}
		av := e.CreateNumberSetValue(vals)

		if nsAv, ok := av.(*types.AttributeValueMemberNS); ok {
			if len(nsAv.Value) != len(vals) {
				t.Errorf("CreateNumberSetValue() length = %v, want %v", len(nsAv.Value), len(vals))
			}

			expectedStrings := []string{"1", "2.5", "3"}
			for i, v := range expectedStrings {
				if i < len(nsAv.Value) && nsAv.Value[i] != v {
					t.Errorf("CreateNumberSetValue() value at %d = %v, want %v", i, nsAv.Value[i], v)
				}
			}
		} else {
			t.Errorf("CreateNumberSetValue() type = %T, want *types.AttributeValueMemberNS", av)
		}
	})
}

type testExprItem struct {
	ID     string            `dynamodbav:"id"`
	Name   string            `dynamodbav:"name"`
	Value  int               `dynamodbav:"value"`
	Status string            `dynamodbav:"status"`
	Tags   []string          `dynamodbav:"tags"`
	Attrs  map[string]string `dynamodbav:"attrs"`
}

func (i testExprItem) HashKey() string { return i.ID }
func (i testExprItem) SortKey() string { return "" }

func TestBuildCondExpression(t *testing.T) {
	t.Run("EmptyConditions", func(t *testing.T) {
		ctx := e.NewExpressionContext()
		expr, err := e.BuildConditionExpression(ctx, nil)
		if err != nil {
			t.Errorf("BuildConditionExpression() error = %v, want nil", err)
		}
		if expr != "" {
			t.Errorf("BuildConditionExpression() = %v, want empty string", expr)
		}
	})

	t.Run("SingleCondition", func(t *testing.T) {
		ctx := e.NewExpressionContext()
		nameField := e.GetField[testExprItem, string]("name")
		conditions := []e.ConditionExpression{nameField.Eq("test")}

		expr, err := e.BuildConditionExpression(ctx, conditions)
		if err != nil {
			t.Errorf("BuildConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "=") {
			t.Errorf("BuildConditionExpression() = %v, want to contain =", expr)
		}
		if len(ctx.AttrNames) == 0 {
			t.Error("attribute names is empty, want non-empty")
		}
		if len(ctx.AttrValues) == 0 {
			t.Error("attribute values is empty, want non-empty")
		}
	})

	t.Run("MultipleConditions", func(t *testing.T) {
		ctx := e.NewExpressionContext()
		nameField := e.GetField[testExprItem, string]("name")
		valueField := e.GetField[testExprItem, int]("value")
		conditions := []e.ConditionExpression{
			nameField.Eq("test"),
			valueField.Gt(100),
		}

		expr, err := e.BuildConditionExpression(ctx, conditions)
		if err != nil {
			t.Errorf("BuildConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "AND") {
			t.Errorf("BuildConditionExpression() = %v, want to contain AND", expr)
		}
		if len(ctx.AttrNames) < 2 {
			t.Errorf("expected at least 2 attribute names, got %d", len(ctx.AttrNames))
		}
		if len(ctx.AttrValues) < 2 {
			t.Errorf("expected at least 2 attribute values, got %d", len(ctx.AttrValues))
		}
	})

	t.Run("ConditionWithError", func(t *testing.T) {
		ctx := e.NewExpressionContext()
		// Force an error by attempting to build with an empty slice
		_, err := e.BuildConditionExpression(ctx, []e.ConditionExpression{})
		// This shouldn't actually error, just return an empty string
		if err != nil {
			t.Errorf("BuildConditionExpression() with empty slice returned error: %v", err)
		}
	})
}

func TestCombineConditions(t *testing.T) {
	t.Run("AndOperator", func(t *testing.T) {
		nameField := e.GetField[testExprItem, string]("name")
		valueField := e.GetField[testExprItem, int]("value")
		conditions := []e.ConditionExpression{
			nameField.Eq("test"),
			valueField.Gt(100),
		}

		combined := e.CombineConditions(conditions, "AND")
		ctx := e.NewExpressionContext()
		expr, err := combined.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "AND") {
			t.Errorf("expr = %v, want to contain AND", expr)
		}
		if !strings.Contains(expr, "(") || !strings.Contains(expr, ")") {
			t.Errorf("expr = %v, want to contain parentheses", expr)
		}
	})

	t.Run("OrOperator", func(t *testing.T) {
		nameField := e.GetField[testExprItem, string]("name")
		valueField := e.GetField[testExprItem, int]("value")
		conditions := []e.ConditionExpression{
			nameField.Eq("test"),
			valueField.Lt(50),
		}

		combined := e.CombineConditions(conditions, "OR")
		ctx := e.NewExpressionContext()
		expr, err := combined.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "OR") {
			t.Errorf("expr = %v, want to contain OR", expr)
		}
		if !strings.Contains(expr, "(") || !strings.Contains(expr, ")") {
			t.Errorf("expr = %v, want to contain parentheses", expr)
		}
	})

	t.Run("EmptyConditions", func(t *testing.T) {
		combined := e.CombineConditions([]e.ConditionExpression{}, "AND")
		ctx := e.NewExpressionContext()
		expr, err := combined.ConditionExpression(ctx)
		if err != nil {
			t.Errorf("ConditionExpression() error = %v, want nil", err)
		}
		if expr != "" {
			t.Errorf("expr = %v, want empty string", expr)
		}
	})

	t.Run("ConditionWithError", func(t *testing.T) {
		// Skip this test since we can't directly create a condition that errors
		// without accessing unexported types
		t.Skip("Cannot test error handling without access to unexported types")
	})
}

type mockUpdateExpression struct {
	result string
	err    error
}

func (m *mockUpdateExpression) UpdateExpression(ctx *e.ExpressionContext) (string, error) {
	if m.err != nil {
		return "", m.err
	}
	return m.result, nil
}

func (m *mockUpdateExpression) Apply(any) error {
	return nil
}

type unsupportedType struct{}

func (u unsupportedType) Apply(any) error { return nil }

func TestBuildUpdateExpression(t *testing.T) {
	t.Run("EmptyUpdates", func(t *testing.T) {
		ctx := e.NewExpressionContext()
		expr, err := e.BuildUpdateExpression(ctx, nil)
		if err != nil {
			t.Errorf("BuildUpdateExpression() error = %v, want nil", err)
		}
		if expr != "" {
			t.Errorf("BuildUpdateExpression() = %v, want empty string", expr)
		}
	})

	t.Run("SetOperation", func(t *testing.T) {
		ctx := e.NewExpressionContext()
		updates := []e.UpdateExpression{
			&mockUpdateExpression{result: "SET name = :val"},
		}

		expr, err := e.BuildUpdateExpression(ctx, updates)
		if err != nil {
			t.Errorf("BuildUpdateExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "SET") {
			t.Errorf("BuildUpdateExpression() = %v, want to contain SET", expr)
		}
	})

	t.Run("MultipleOperations", func(t *testing.T) {
		ctx := e.NewExpressionContext()
		updates := []e.UpdateExpression{
			&mockUpdateExpression{result: "SET name = :val1"},
			&mockUpdateExpression{result: "ADD count :val2"},
			&mockUpdateExpression{result: "REMOVE old_field"},
			&mockUpdateExpression{result: "DELETE tags :val3"},
		}

		expr, err := e.BuildUpdateExpression(ctx, updates)
		if err != nil {
			t.Errorf("BuildUpdateExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "SET") {
			t.Errorf("BuildUpdateExpression() = %v, want to contain SET", expr)
		}
		if !strings.Contains(expr, "ADD") {
			t.Errorf("BuildUpdateExpression() = %v, want to contain ADD", expr)
		}
		if !strings.Contains(expr, "REMOVE") {
			t.Errorf("BuildUpdateExpression() = %v, want to contain REMOVE", expr)
		}
		if !strings.Contains(expr, "DELETE") {
			t.Errorf("BuildUpdateExpression() = %v, want to contain DELETE", expr)
		}
	})

	t.Run("UpdateWithError", func(t *testing.T) {
		ctx := e.NewExpressionContext()
		updates := []e.UpdateExpression{
			&mockUpdateExpression{result: "", err: fmt.Errorf("simulated error")},
		}

		_, err := e.BuildUpdateExpression(ctx, updates)

		if err == nil {
			t.Error("BuildUpdateExpression() error = nil, want error")
		}
	})
}

func TestApplyExpressionAttributes(t *testing.T) {
	t.Run("EmptyAttributes", func(t *testing.T) {
		ctx := e.NewExpressionContext()
		input := &dynamodb.QueryInput{}
		e.ApplyExpressionAttributes(ctx, input)

		if input.ExpressionAttributeNames != nil {
			t.Error("ExpressionAttributeNames should be nil when no attributes to apply")
		}
		if input.ExpressionAttributeValues != nil {
			t.Error("ExpressionAttributeValues should be nil when no attributes to apply")
		}
	})

	t.Run("PutItemInput", func(t *testing.T) {
		ctx := e.NewExpressionContext()
		ctx.AttrNames["#n0"] = "name"
		ctx.AttrValues[":v0"] = &types.AttributeValueMemberS{Value: "test"}

		input := &dynamodb.PutItemInput{}
		e.ApplyExpressionAttributes(ctx, input)

		if input.ExpressionAttributeNames == nil || len(input.ExpressionAttributeNames) != 1 {
			t.Error("ExpressionAttributeNames not properly applied")
		}
		if input.ExpressionAttributeValues == nil || len(input.ExpressionAttributeValues) != 1 {
			t.Error("ExpressionAttributeValues not properly applied")
		}
	})

	t.Run("UpdateItemInput", func(t *testing.T) {
		ctx := e.NewExpressionContext()
		ctx.AttrNames["#n0"] = "name"
		ctx.AttrValues[":v0"] = &types.AttributeValueMemberS{Value: "test"}

		input := &dynamodb.UpdateItemInput{}
		e.ApplyExpressionAttributes(ctx, input)

		if input.ExpressionAttributeNames == nil || len(input.ExpressionAttributeNames) != 1 {
			t.Error("ExpressionAttributeNames not properly applied")
		}
		if input.ExpressionAttributeValues == nil || len(input.ExpressionAttributeValues) != 1 {
			t.Error("ExpressionAttributeValues not properly applied")
		}
	})

	t.Run("DeleteItemInput", func(t *testing.T) {
		ctx := e.NewExpressionContext()
		ctx.AttrNames["#n0"] = "name"
		ctx.AttrValues[":v0"] = &types.AttributeValueMemberS{Value: "test"}

		input := &dynamodb.DeleteItemInput{}
		e.ApplyExpressionAttributes(ctx, input)

		if input.ExpressionAttributeNames == nil || len(input.ExpressionAttributeNames) != 1 {
			t.Error("ExpressionAttributeNames not properly applied")
		}
		if input.ExpressionAttributeValues == nil || len(input.ExpressionAttributeValues) != 1 {
			t.Error("ExpressionAttributeValues not properly applied")
		}
	})

	t.Run("QueryInput", func(t *testing.T) {
		ctx := e.NewExpressionContext()
		ctx.AttrNames["#n0"] = "name"
		ctx.AttrValues[":v0"] = &types.AttributeValueMemberS{Value: "test"}

		input := &dynamodb.QueryInput{}
		e.ApplyExpressionAttributes(ctx, input)

		if input.ExpressionAttributeNames == nil || len(input.ExpressionAttributeNames) != 1 {
			t.Error("ExpressionAttributeNames not properly applied")
		}
		if input.ExpressionAttributeValues == nil || len(input.ExpressionAttributeValues) != 1 {
			t.Error("ExpressionAttributeValues not properly applied")
		}
	})

	t.Run("ScanInput", func(t *testing.T) {
		ctx := e.NewExpressionContext()
		ctx.AttrNames["#n0"] = "name"
		ctx.AttrValues[":v0"] = &types.AttributeValueMemberS{Value: "test"}

		input := &dynamodb.ScanInput{}
		e.ApplyExpressionAttributes(ctx, input)

		if input.ExpressionAttributeNames == nil || len(input.ExpressionAttributeNames) != 1 {
			t.Error("ExpressionAttributeNames not properly applied")
		}
		if input.ExpressionAttributeValues == nil || len(input.ExpressionAttributeValues) != 1 {
			t.Error("ExpressionAttributeValues not properly applied")
		}
	})

	t.Run("MergeExistingValues", func(t *testing.T) {
		ctx := e.NewExpressionContext()
		ctx.AttrValues[":v0"] = &types.AttributeValueMemberS{Value: "test"}

		input := &dynamodb.QueryInput{
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":existing": &types.AttributeValueMemberN{Value: "123"},
			},
		}

		e.ApplyExpressionAttributes(ctx, input)

		if len(input.ExpressionAttributeValues) != 2 {
			t.Errorf("ExpressionAttributeValues should have 2 entries after merge, got %d", len(input.ExpressionAttributeValues))
		}
		if _, exists := input.ExpressionAttributeValues[":existing"]; !exists {
			t.Error("Existing ExpressionAttributeValues were lost")
		}
		if _, exists := input.ExpressionAttributeValues[":v0"]; !exists {
			t.Error("New ExpressionAttributeValues were not added")
		}
	})
}

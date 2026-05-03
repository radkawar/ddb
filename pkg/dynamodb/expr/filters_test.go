package expr_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	e "github.com/radkawar/ddb/pkg/dynamodb/expr"
)

func TestSizeFieldFilters(t *testing.T) {
	t.Run("FilterEq", func(t *testing.T) {
		stringSetField := e.GetStringSetField[testItemForFieldsConditions]("Tags")
		sizeField := stringSetField.Size()
		filter := sizeField.FilterEq(5)

		ctx := e.NewExpressionContext()
		expr, err := filter.FilterExpression(ctx)
		if err != nil {
			t.Errorf("FilterExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "size(") {
			t.Errorf("expr = %v, want to contain size(", expr)
		}
		if !strings.Contains(expr, "= :") {
			t.Errorf("expr = %v, want to contain = :", expr)
		}
	})

	t.Run("FilterGt", func(t *testing.T) {
		listField := e.GetListField[testItemForFieldsConditions, string]("List")
		sizeField := listField.Size()
		filter := sizeField.FilterGt(10)

		ctx := e.NewExpressionContext()
		expr, err := filter.FilterExpression(ctx)
		if err != nil {
			t.Errorf("FilterExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "size(") {
			t.Errorf("expr = %v, want to contain size(", expr)
		}
		if !strings.Contains(expr, "> :") {
			t.Errorf("expr = %v, want to contain > :", expr)
		}
	})

	t.Run("FilterLt", func(t *testing.T) {
		mapField := e.GetMapField[testItemForFieldsConditions, string, string]("Attributes")
		sizeField := mapField.Size()
		filter := sizeField.FilterLt(3)

		ctx := e.NewExpressionContext()
		expr, err := filter.FilterExpression(ctx)
		if err != nil {
			t.Errorf("FilterExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "size(") {
			t.Errorf("expr = %v, want to contain size(", expr)
		}
		if !strings.Contains(expr, "< :") {
			t.Errorf("expr = %v, want to contain < :", expr)
		}
	})

	t.Run("FilterBetween", func(t *testing.T) {
		numberSetField := e.GetNumberSetField[testItemForFieldsConditions]("Numbers")
		sizeField := numberSetField.Size()
		filter := sizeField.FilterBetween(5, 10)

		ctx := e.NewExpressionContext()
		expr, err := filter.FilterExpression(ctx)
		if err != nil {
			t.Errorf("FilterExpression() error = %v, want nil", err)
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

	t.Run("VerifyFilterExpressionFormat", func(t *testing.T) {
		// Verify that size() wraps the attribute placeholder correctly in filters
		binarySetField := e.GetBinarySetField[testItemForFieldsConditions]("BinaryData")
		sizeField := binarySetField.Size()
		filter := sizeField.FilterGe(1)

		ctx := e.NewExpressionContext()
		expr, err := filter.FilterExpression(ctx)
		if err != nil {
			t.Errorf("FilterExpression() error = %v, want nil", err)
		}

		// The expression should be like: size(#n0_0) >= :val_BinaryData_1
		// where #n0_0 maps to "BinaryData" in AttrNames
		if !strings.HasPrefix(expr, "size(#n") {
			t.Errorf("expr = %v, want to start with size(#n", expr)
		}

		// Verify the attribute name mapping
		var foundBinaryDataMapping bool
		for placeholder, name := range ctx.AttrNames {
			if name == "BinaryData" {
				foundBinaryDataMapping = true
				if !strings.Contains(expr, fmt.Sprintf("size(%s)", placeholder)) {
					t.Errorf("expr = %v, want to contain size(%s)", expr, placeholder)
				}
			}
		}
		if !foundBinaryDataMapping {
			t.Errorf("AttrNames = %v, want to contain mapping to 'BinaryData'", ctx.AttrNames)
		}
	})

	t.Run("ComplexFilterWithSize", func(t *testing.T) {
		// Test complex filter combining size with other operations
		stringSetField := e.GetStringSetField[testItemForFieldsConditions]("Tags")

		filter := e.FilterAnd(
			stringSetField.FilterContains("important"),
			stringSetField.Size().FilterLt(10),
		)

		ctx := e.NewExpressionContext()
		expr, err := filter.FilterExpression(ctx)
		if err != nil {
			t.Errorf("FilterExpression() error = %v, want nil", err)
		}

		// Should contain both contains and size
		if !strings.Contains(expr, "contains(") {
			t.Errorf("expr = %v, want to contain contains(", expr)
		}
		if !strings.Contains(expr, "size(") {
			t.Errorf("expr = %v, want to contain size(", expr)
		}
		if !strings.Contains(expr, "AND") {
			t.Errorf("expr = %v, want to contain AND", expr)
		}
	})
}

// TestFieldFilterSize tests the generic FilterSize method on Field[T]
func TestFieldFilterSize(t *testing.T) {
	t.Run("GenericFieldFilterSize", func(t *testing.T) {
		// Test using the generic Field[T].FilterSize() method
		field := e.GetField[testItemForFieldsConditions, []string]("Tags")
		sizeField := field.FilterSize()
		filter := sizeField.FilterEq(3)

		ctx := e.NewExpressionContext()
		expr, err := filter.FilterExpression(ctx)
		if err != nil {
			t.Errorf("FilterExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "size(") {
			t.Errorf("expr = %v, want to contain size(", expr)
		}
		if !strings.Contains(expr, "= :") {
			t.Errorf("expr = %v, want to contain = :", expr)
		}

		// Verify it uses the correct attribute name
		var foundTagsMapping bool
		for _, name := range ctx.AttrNames {
			if name == "tags" {
				foundTagsMapping = true
				break
			}
		}
		if !foundTagsMapping {
			t.Errorf("AttrNames = %v, want to contain mapping to 'tags'", ctx.AttrNames)
		}
	})

	t.Run("FilterIsEmpty", func(t *testing.T) {
		// Test the FilterIsEmpty convenience method
		field := e.GetField[testItemForFieldsConditions, map[string]string]("Attributes")
		filter := field.FilterIsEmpty()

		ctx := e.NewExpressionContext()
		expr, err := filter.FilterExpression(ctx)
		if err != nil {
			t.Errorf("FilterExpression() error = %v, want nil", err)
		}
		if !strings.Contains(expr, "size(") {
			t.Errorf("expr = %v, want to contain size(", expr)
		}
		if !strings.Contains(expr, "= :") {
			t.Errorf("expr = %v, want to contain = :", expr)
		}

		// Should compare with 0
		foundZero := false
		for _, v := range ctx.AttrValues {
			if nv, ok := v.(*types.AttributeValueMemberN); ok && nv.Value == "0" {
				foundZero = true
				break
			}
		}
		if !foundZero {
			t.Errorf("AttrValues = %v, want to contain value '0'", ctx.AttrValues)
		}
	})
}

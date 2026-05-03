package expr_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	e "github.com/radkawar/ddb/pkg/dynamodb/expr"
)

// Define test item types for testing
type testFieldItem struct {
	ID          string            `dynamodbav:"id"`
	Name        string            `dynamodbav:"name"`
	Value       int               `dynamodbav:"value"`
	Tags        []string          `dynamodbav:"tags"`
	Attributes  map[string]string `dynamodbav:"attributes"`
	NestedField struct {
		Child string `dynamodbav:"child"`
	} `dynamodbav:"nested_field"`
}

func (i testFieldItem) HashKey() string { return i.ID }
func (i testFieldItem) SortKey() string { return "" }

// Define a test struct with uppercase field tags for testing case sensitivity
type testUppercaseTagItem struct {
	ID         string            `dynamodbav:"ID"`
	FirstName  string            `dynamodbav:"FIRST_NAME"`
	LastName   string            `dynamodbav:"Last_Name"` // Mixed case
	Age        int               `dynamodbav:"AGE"`
	Properties map[string]string `dynamodbav:"PROPS"`
	Scores     []int             `dynamodbav:"SCORES"`
}

func (i testUppercaseTagItem) HashKey() string { return i.ID }
func (i testUppercaseTagItem) SortKey() string { return "" }

func TestNewExpressionContext(t *testing.T) {
	ctx := e.NewExpressionContext()

	if ctx == nil {
		t.Fatal("NewExpressionContext returned nil")
	}

	if ctx.AttrNames == nil {
		t.Error("AttrNames map is nil")
	}

	if ctx.AttrValues == nil {
		t.Error("AttrValues map is nil")
	}

	if ctx.UsedPaths == nil {
		t.Error("UsedPaths map is nil")
	}
}

func TestGetAttributePath(t *testing.T) {
	// Test simple field path
	t.Run("SimpleField", func(t *testing.T) {
		field := e.GetField[testFieldItem, string]("Name")
		ctx := e.NewExpressionContext()

		// Access the attribute path via a condition function
		condition := field.Eq("test-value")
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process condition: %v", err)
		}

		if expr == "" {
			t.Error("Empty condition expression")
		}

		// The generated path should contain a placeholder
		if !strings.Contains(expr, "#") {
			t.Errorf("Expected path to contain placeholder, got: %s", expr)
		}

		// AttrNames should contain the field name
		found := false
		for _, v := range ctx.AttrNames {
			if v == "name" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected to find 'name' in attribute names, got: %v", ctx.AttrNames)
		}
	})

	// Test nested field path
	t.Run("NestedField", func(t *testing.T) {
		field := e.GetField[testFieldItem, string]("NestedField.Child")
		ctx := e.NewExpressionContext()

		// Access the attribute path via a condition function
		condition := field.Eq("test-value")
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process condition: %v", err)
		}

		if expr == "" {
			t.Error("Empty condition expression")
		}

		// The generated path should contain dots for nested paths
		if !strings.Contains(expr, ".") {
			t.Errorf("Expected nested path to contain dots, got: %s", expr)
		}

		// Should have multiple placeholders for nested paths
		placeholderCount := strings.Count(expr, "#")
		if placeholderCount < 2 {
			t.Errorf("Expected at least 2 placeholders in nested path, got: %d", placeholderCount)
		}

		// The map keys for nested field names may vary, just check that we have enough attribute names
		if len(ctx.AttrNames) < 2 {
			t.Errorf("Expected at least 2 attribute names, got: %d", len(ctx.AttrNames))
		}
	})
}

func TestGetValuePlaceholder(t *testing.T) {
	// Test by making conditions that use value placeholders
	t.Run("MultipleCalls", func(t *testing.T) {
		field := e.GetField[testFieldItem, string]("Name")
		ctx := e.NewExpressionContext()

		// Create two conditions with the same field
		condition1 := field.Eq("value1")
		condition2 := field.Eq("value2")

		// Generate expressions
		_, err1 := condition1.ConditionExpression(ctx)
		if err1 != nil {
			t.Fatalf("First condition failed: %v", err1)
		}

		_, err2 := condition2.ConditionExpression(ctx)
		if err2 != nil {
			t.Fatalf("Second condition failed: %v", err2)
		}

		// Should have two different attribute values
		if len(ctx.AttrValues) != 2 {
			t.Errorf("Expected 2 attribute values, got %d", len(ctx.AttrValues))
		}
	})

	// Test with suffix
	t.Run("WithSuffix", func(t *testing.T) {
		field := e.GetField[testFieldItem, int]("Value")
		ctx := e.NewExpressionContext()

		// Create a between condition which uses suffixes
		condition := field.Between(10, 20)
		_, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Condition failed: %v", err)
		}

		// Should have two different attribute values with different keys
		if len(ctx.AttrValues) != 2 {
			t.Errorf("Expected 2 attribute values, got %d", len(ctx.AttrValues))
		}

		// Keys should be different and contain suffixes
		keys := make([]string, 0, len(ctx.AttrValues))
		for k := range ctx.AttrValues {
			keys = append(keys, k)
		}

		if len(keys) == 2 && keys[0] == keys[1] {
			t.Errorf("Expected different keys for attribute values, got: %s and %s", keys[0], keys[1])
		}
	})
}

func TestFieldCreation(t *testing.T) {
	t.Run("GetField", func(t *testing.T) {
		field := e.GetField[testFieldItem, string]("Name")

		// Check that the field has correct type
		if reflect.TypeOf(field).String() != "expr.Field[string]" {
			t.Errorf("Expected Field[string], got %T", field)
		}

		// Use the field with a condition to validate it's working
		condition := field.Eq("test")
		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to use field: %v", err)
		}
		if expr == "" {
			t.Error("Empty expression from field")
		}
	})

	t.Run("GetStringSetField", func(t *testing.T) {
		field := e.GetStringSetField[testFieldItem]("Tags")

		// Check that the field has correct type
		if reflect.TypeOf(field).String() != "expr.StringSetField" {
			t.Errorf("Expected StringSetField, got %T", field)
		}

		// Use the field to verify it's working
		update := field.Add([]string{"tag1"})
		ctx := e.NewExpressionContext()
		expr, err := update.UpdateExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to use field: %v", err)
		}
		if expr == "" {
			t.Error("Empty expression from field")
		}
	})

	t.Run("GetMapField", func(t *testing.T) {
		field := e.GetMapField[testFieldItem, string, string]("Attributes")

		// Check that the field has correct type
		actualType := reflect.TypeOf(field).String()
		if !strings.Contains(actualType, "MapField") {
			t.Errorf("Expected type containing MapField, got %s", actualType)
		}

		// Use the field to verify it's working
		update := field.SetAttribute("color", "red")
		ctx := e.NewExpressionContext()
		expr, err := update.UpdateExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to use field: %v", err)
		}
		if expr == "" {
			t.Error("Empty expression from field")
		}
	})

	t.Run("GetListField", func(t *testing.T) {
		field := e.GetListField[testFieldItem, string]("Tags")

		// Check that the field has correct type
		actualType := reflect.TypeOf(field).String()
		if !strings.Contains(actualType, "ListField") {
			t.Errorf("Expected type containing ListField, got %s", actualType)
		}

		// Use the field to verify it's working
		update := field.Append([]string{"new-tag"})
		ctx := e.NewExpressionContext()
		expr, err := update.UpdateExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to use field: %v", err)
		}
		if expr == "" {
			t.Error("Empty expression from field")
		}
	})
}

func TestFieldTypes(t *testing.T) {
	// Test StringSetField operations
	t.Run("StringSetField", func(t *testing.T) {
		field := e.GetStringSetField[testFieldItem]("Tags")
		deleteExpr := field.Delete([]string{"tag1", "tag2"})

		ctx := e.NewExpressionContext()
		expr, err := deleteExpr.UpdateExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process StringSetField.Delete: %v", err)
		}

		if expr == "" {
			t.Fatal("Empty update expression")
		}

		if !strings.Contains(expr, "DELETE") {
			t.Errorf("Expected DELETE operation, got: %s", expr)
		}

		// Verify values has StringSet
		attrValuePlaceholder := ""
		for k, v := range ctx.AttrValues {
			if ss, ok := v.(*types.AttributeValueMemberSS); ok {
				attrValuePlaceholder = k
				if len(ss.Value) != 2 {
					t.Errorf("Expected StringSet with 2 values, got: %v", ss.Value)
				}
				break
			}
		}

		if attrValuePlaceholder == "" {
			t.Fatal("Failed to find StringSet attribute value")
		}
	})

	// Test ListField operations
	t.Run("ListField", func(t *testing.T) {
		field := e.GetListField[testFieldItem, string]("Tags")
		prependExpr := field.Prepend([]string{"tag1", "tag2"})

		ctx := e.NewExpressionContext()
		expr, err := prependExpr.UpdateExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process ListField.Prepend: %v", err)
		}

		if expr == "" {
			t.Fatal("Empty update expression")
		}

		if !strings.Contains(expr, "SET") {
			t.Errorf("Expected SET operation, got: %s", expr)
		}

		if !strings.Contains(expr, "list_append") {
			t.Errorf("Expected list_append function, got: %s", expr)
		}
	})

	// Test MapField operations
	t.Run("MapField", func(t *testing.T) {
		field := e.GetMapField[testFieldItem, string, any]("Attributes")
		setAttrExpr := field.SetAttribute("color", "red")

		ctx := e.NewExpressionContext()
		expr, err := setAttrExpr.UpdateExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process MapField.SetAttribute: %v", err)
		}

		if expr == "" {
			t.Fatal("Empty update expression")
		}

		if !strings.Contains(expr, "SET") {
			t.Errorf("Expected SET operation, got: %s", expr)
		}

		if !strings.Contains(expr, ".") {
		}

		// Test RemoveAttribute
		removeAttrExpr := field.RemoveAttribute("color")

		ctx = e.NewExpressionContext()
		expr, err = removeAttrExpr.UpdateExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process MapField.RemoveAttribute: %v", err)
		}

		if expr == "" {
			t.Fatal("Empty update expression")
		}

		if !strings.Contains(expr, "REMOVE") {
			t.Errorf("Expected REMOVE operation, got: %s", expr)
		}
	})
}

func TestNestedFields(t *testing.T) {
	t.Run("GetNestedField", func(t *testing.T) {
		baseField := e.GetField[testFieldItem, any]("NestedField")
		nestedField := baseField.GetNestedField("Child")

		// Use the nested field to verify it works
		condition := nestedField.Eq("test-value")
		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process nested field condition: %v", err)
		}

		if expr == "" {
			t.Error("Empty expression from nested field")
		}

		// Should have path notation with dot
		if !strings.Contains(expr, ".") {
			t.Errorf("Expected nested path with dot notation, got: %s", expr)
		}
	})

	t.Run("GetNestedTypedField", func(t *testing.T) {
		baseField := e.GetField[testFieldItem, any]("NestedField")
		nestedField := e.GetNestedTypedField[any, string](baseField, "Child")

		// Type should be Field[string]
		if reflect.TypeOf(nestedField).String() != "expr.Field[string]" {
			t.Errorf("Expected Field[string], got %T", nestedField)
		}

		// Use the typed nested field
		condition := nestedField.Eq("test-value")
		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process typed nested field condition: %v", err)
		}

		if expr == "" {
			t.Error("Empty expression from typed nested field")
		}
	})
}

func TestGetFieldInfo(t *testing.T) {
	t.Run("SimpleField", func(t *testing.T) {
		// This is tested indirectly through GetField
		field := e.GetField[testFieldItem, string]("Name")

		// Test by accessing field properties through a condition
		condition := field.Eq("test")
		ctx := e.NewExpressionContext()
		_, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to create condition: %v", err)
		}

		// Verify the field name was properly mapped to its attribute name
		foundName := false
		for _, v := range ctx.AttrNames {
			if v == "name" { // lowercase due to dynamodbav tag
				foundName = true
				break
			}
		}

		if !foundName {
			t.Errorf("Expected to find attribute name 'name' but found: %v", ctx.AttrNames)
		}
	})

	t.Run("NestedField", func(t *testing.T) {
		// Test a nested field
		field := e.GetField[testFieldItem, string]("NestedField.Child")

		// Create a condition to verify the field was created correctly
		condition := field.Eq("test")
		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to create condition: %v", err)
		}

		// For nested fields, the path notation should be preserved
		if !strings.Contains(expr, ".") {
			t.Errorf("Expected nested path notation with dot, got: %s", expr)
		}
	})
}

func TestGetTypeForReflection(t *testing.T) {
	// This is tested indirectly through all GetField* functions
	t.Run("CorrectTypeDeduction", func(t *testing.T) {
		// Get a string field
		stringField := e.GetField[testFieldItem, string]("Name")

		// Use the field to verify it has the right type
		val := "test"
		condition := stringField.Eq(val)
		ctx := e.NewExpressionContext()
		_, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed with type mismatch: %v", err)
		}

		// The attribute values should contain a string value
		var foundString bool
		for _, v := range ctx.AttrValues {
			if sv, ok := v.(*types.AttributeValueMemberS); ok {
				if sv.Value == val {
					foundString = true
					break
				}
			}
		}

		if !foundString {
			t.Errorf("Expected to find string value %q in attribute values but got: %v", val, ctx.AttrValues)
		}
	})

	t.Run("NumericType", func(t *testing.T) {
		// Get a numeric field
		intField := e.GetField[testFieldItem, int]("Value")

		// Use the field with a numeric value
		val := 42
		condition := intField.Eq(val)
		ctx := e.NewExpressionContext()
		_, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed with type mismatch: %v", err)
		}

		// The attribute values should contain a numeric value
		var foundNumber bool
		for _, v := range ctx.AttrValues {
			if nv, ok := v.(*types.AttributeValueMemberN); ok {
				if nv.Value == "42" {
					foundNumber = true
					break
				}
			}
		}

		if !foundNumber {
			t.Errorf("Expected to find numeric value 42 in attribute values but got: %v", ctx.AttrValues)
		}
	})
}

// TestUppercaseTags verifies that the library correctly handles uppercase DynamoDB field tags
func TestUppercaseTags(t *testing.T) {
	t.Run("SimpleUppercaseField", func(t *testing.T) {
		field := e.GetField[testUppercaseTagItem, string]("FirstName")
		ctx := e.NewExpressionContext()

		// Create a condition to trigger attribute path generation
		condition := field.Eq("Alice")
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process condition: %v", err)
		}

		if expr == "" {
			t.Error("Empty condition expression")
		}

		// Check that the uppercase tag name is preserved in attribute names
		foundUppercase := false
		for _, v := range ctx.AttrNames {
			if v == "FIRST_NAME" { // Should match the tag exactly, preserving case
				foundUppercase = true
				break
			}
		}
		if !foundUppercase {
			t.Errorf("Expected to find 'FIRST_NAME' in attribute names, got: %v", ctx.AttrNames)
		}
	})

	t.Run("MixedCaseField", func(t *testing.T) {
		field := e.GetField[testUppercaseTagItem, string]("LastName")
		ctx := e.NewExpressionContext()

		// Create a condition to trigger attribute path generation
		condition := field.Eq("Smith")
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process condition: %v", err)
		}

		if expr == "" {
			t.Error("Empty condition expression")
		}

		// Check that the mixed case tag name is preserved in attribute names
		foundMixedCase := false
		for _, v := range ctx.AttrNames {
			if v == "Last_Name" { // Should match the tag exactly, preserving case
				foundMixedCase = true
				break
			}
		}
		if !foundMixedCase {
			t.Errorf("Expected to find 'Last_Name' in attribute names, got: %v", ctx.AttrNames)
		}
	})

	t.Run("UppercaseNumberField", func(t *testing.T) {
		field := e.GetField[testUppercaseTagItem, int]("Age")
		ctx := e.NewExpressionContext()

		// Create a condition to trigger attribute path generation
		condition := field.Gt(30)
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process condition: %v", err)
		}

		if expr == "" {
			t.Error("Empty condition expression")
		}

		// Check that the uppercase tag name is preserved in attribute names
		foundUppercase := false
		for _, v := range ctx.AttrNames {
			if v == "AGE" {
				foundUppercase = true
				break
			}
		}
		if !foundUppercase {
			t.Errorf("Expected to find 'AGE' in attribute names, got: %v", ctx.AttrNames)
		}

		// Also verify the numeric value is correctly processed
		foundNumber := false
		for _, v := range ctx.AttrValues {
			if nv, ok := v.(*types.AttributeValueMemberN); ok {
				if nv.Value == "30" {
					foundNumber = true
					break
				}
			}
		}
		if !foundNumber {
			t.Errorf("Expected to find numeric value 30 in attribute values, got: %v", ctx.AttrValues)
		}
	})

	t.Run("UppercaseMapField", func(t *testing.T) {
		mapField := e.GetMapField[testUppercaseTagItem, string, string]("Properties")
		ctx := e.NewExpressionContext()

		// Create a condition using map key operations
		condition := mapField.ContainsKey("color")
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process condition: %v", err)
		}

		if expr == "" {
			t.Error("Empty condition expression")
		}

		// Verify the uppercase tag name is used in the expression
		foundUppercase := false
		for _, v := range ctx.AttrNames {
			if v == "PROPS" {
				foundUppercase = true
				break
			}
		}
		if !foundUppercase {
			t.Errorf("Expected to find 'PROPS' in attribute names, got: %v", ctx.AttrNames)
		}

		// Test MapField.SetAttribute with uppercase tags
		update := mapField.SetAttribute("color", "blue")
		updateCtx := e.NewExpressionContext()
		updateExpr, err := update.UpdateExpression(updateCtx)
		if err != nil {
			t.Fatalf("Failed to process update: %v", err)
		}

		if updateExpr == "" {
			t.Error("Empty update expression")
		}

		// Verify the uppercase tag is used in the update expression
		foundUppercaseInUpdate := false
		for _, v := range updateCtx.AttrNames {
			if v == "PROPS" {
				foundUppercaseInUpdate = true
				break
			}
		}
		if !foundUppercaseInUpdate {
			t.Errorf("Expected to find 'PROPS' in update attribute names, got: %v", updateCtx.AttrNames)
		}
	})

	t.Run("UppercaseListField", func(t *testing.T) {
		listField := e.GetListField[testUppercaseTagItem, int]("Scores")
		ctx := e.NewExpressionContext()

		// Test adding elements to a list
		update := listField.Append([]int{95, 98})
		expr, err := update.UpdateExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process update: %v", err)
		}

		if expr == "" {
			t.Error("Empty update expression")
		}

		// Verify the uppercase tag name is used
		foundUppercase := false
		for _, v := range ctx.AttrNames {
			if v == "SCORES" {
				foundUppercase = true
				break
			}
		}
		if !foundUppercase {
			t.Errorf("Expected to find 'SCORES' in attribute names, got: %v", ctx.AttrNames)
		}

		// Test ListField operations with Index
		indexField := listField.GetIndex(0)
		condCtx := e.NewExpressionContext()
		condition := indexField.Eq(85)
		condExpr, err := condition.ConditionExpression(condCtx)
		if err != nil {
			t.Fatalf("Failed to process condition: %v", err)
		}

		if condExpr == "" {
			t.Error("Empty condition expression")
		}

		// Verify the uppercase tag is used with the index notation
		foundUppercaseIndex := false
		for _, v := range condCtx.AttrNames {
			// For index access, the attribute name will include the index notation,
			// so we check if it starts with SCORES instead of exact match
			if strings.HasPrefix(v, "SCORES") {
				foundUppercaseIndex = true
				break
			}
		}
		if !foundUppercaseIndex {
			t.Errorf("Expected to find 'SCORES' in index condition attribute names, got: %v", condCtx.AttrNames)
		}
	})

	t.Run("ComplexConditionsWithUppercase", func(t *testing.T) {
		firstName := e.GetField[testUppercaseTagItem, string]("FirstName")
		lastName := e.GetField[testUppercaseTagItem, string]("LastName")
		age := e.GetField[testUppercaseTagItem, int]("Age")

		// Create a complex condition combining multiple uppercase fields
		condition := e.And(
			e.Or(
				firstName.Contains("John"),
				lastName.HasPrefix("Smith"),
			),
			age.Between(25, 45),
		)

		ctx := e.NewExpressionContext()
		expr, err := condition.ConditionExpression(ctx)
		if err != nil {
			t.Fatalf("Failed to process complex condition: %v", err)
		}

		if expr == "" {
			t.Error("Empty condition expression")
		}

		// Verify all uppercase field names are present
		foundFirstName := false
		foundLastName := false
		foundAge := false

		for _, v := range ctx.AttrNames {
			switch v {
			case "FIRST_NAME":
				foundFirstName = true
			case "Last_Name":
				foundLastName = true
			case "AGE":
				foundAge = true
			}
		}

		if !foundFirstName {
			t.Error("Expected to find 'FIRST_NAME' in attribute names")
		}
		if !foundLastName {
			t.Error("Expected to find 'Last_Name' in attribute names")
		}
		if !foundAge {
			t.Error("Expected to find 'AGE' in attribute names")
		}

		// Should have values for all conditions
		if len(ctx.AttrValues) < 4 { // 1 for firstName, 1 for lastName, 2 for age.Between
			t.Errorf("Expected at least 4 attribute values, got %d: %v", len(ctx.AttrValues), ctx.AttrValues)
		}
	})
}

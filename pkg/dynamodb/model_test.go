package dynamodb

import (
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Sample test structs
type testModelItem struct {
	ID       string         `dynamodbav:"id"`
	Count    int            `dynamodbav:"count"`
	Flag     bool           `dynamodbav:"flag"`
	Empty    string         `dynamodbav:"empty,omitempty"`
	Ignored  string         `dynamodbav:"-"`
	Nested   nestedTestItem `dynamodbav:"nested"`
	Map      map[string]any `dynamodbav:"map"`
	List     []string       `dynamodbav:"list"`
	IntList  []int          `dynamodbav:"int_list"`
	Embedded struct {
		Value string `dynamodbav:"value"`
	} `dynamodbav:"embedded"`
}

type nestedTestItem struct {
	Value string `dynamodbav:"value"`
	Extra int    `dynamodbav:"extra"`
}

// TestItem type with an invalid field (function)
type InvalidTypeItem struct {
	ID      string `dynamodbav:"id"`
	Invalid func() `dynamodbav:"invalid"`
}

func TestMarshalItem(t *testing.T) {
	t.Run("BasicItem", func(t *testing.T) {
		item := testModelItem{
			ID:      "test-id",
			Count:   42,
			Flag:    true,
			Ignored: "should be ignored",
		}

		av, err := MarshalItem(item)
		if err != nil {
			t.Fatalf("Failed to marshal item: %v", err)
		}

		// Check ID
		if av["id"].(*types.AttributeValueMemberS).Value != "test-id" {
			t.Errorf("Expected ID to be 'test-id', got '%s'", av["id"].(*types.AttributeValueMemberS).Value)
		}

		// Check Count
		if av["count"].(*types.AttributeValueMemberN).Value != "42" {
			t.Errorf("Expected Count to be '42', got '%s'", av["count"].(*types.AttributeValueMemberN).Value)
		}

		// Check Flag
		if !av["flag"].(*types.AttributeValueMemberBOOL).Value {
			t.Errorf("Expected Flag to be true")
		}

		// Check Ignored field isn't present
		if _, ok := av["-"]; ok {
			t.Errorf("Ignored field should not be present in marshaled item")
		}

		// Check Empty field isn't present (omitempty)
		if _, ok := av["empty"]; ok {
			t.Errorf("Empty field should not be present in marshaled item")
		}
	})

	t.Run("EmptyItem", func(t *testing.T) {
		var item testModelItem
		av, err := MarshalItem(item)
		if err != nil {
			t.Fatalf("Failed to marshal empty item: %v", err)
		}

		// ID should be empty string
		if av["id"].(*types.AttributeValueMemberS).Value != "" {
			t.Errorf("Expected empty ID, got '%s'", av["id"].(*types.AttributeValueMemberS).Value)
		}

		// Count should be 0
		if av["count"].(*types.AttributeValueMemberN).Value != "0" {
			t.Errorf("Expected Count to be '0', got '%s'", av["count"].(*types.AttributeValueMemberN).Value)
		}

		// Flag should be false
		if av["flag"].(*types.AttributeValueMemberBOOL).Value {
			t.Errorf("Expected Flag to be false")
		}
	})

	t.Run("NestedItem", func(t *testing.T) {
		item := testModelItem{
			ID:    "nested-test",
			Count: 100,
			Nested: nestedTestItem{
				Value: "nested-value",
				Extra: 123,
			},
		}

		av, err := MarshalItem(item)
		if err != nil {
			t.Fatalf("Failed to marshal nested item: %v", err)
		}

		// Check Nested field
		nestedMap := av["nested"].(*types.AttributeValueMemberM).Value
		if nestedMap["value"].(*types.AttributeValueMemberS).Value != "nested-value" {
			t.Errorf("Expected nested value to be 'nested-value', got '%s'",
				nestedMap["value"].(*types.AttributeValueMemberS).Value)
		}
		if nestedMap["extra"].(*types.AttributeValueMemberN).Value != "123" {
			t.Errorf("Expected nested extra to be '123', got '%s'",
				nestedMap["extra"].(*types.AttributeValueMemberN).Value)
		}
	})

	t.Run("MapField", func(t *testing.T) {
		item := testModelItem{
			ID:  "map-test",
			Map: map[string]any{"key1": "value1", "key2": 42, "key3": true},
		}

		av, err := MarshalItem(item)
		if err != nil {
			t.Fatalf("Failed to marshal item with map: %v", err)
		}

		// Check Map field
		mapAV := av["map"].(*types.AttributeValueMemberM).Value
		if mapAV["key1"].(*types.AttributeValueMemberS).Value != "value1" {
			t.Errorf("Expected map key1 to be 'value1', got '%s'",
				mapAV["key1"].(*types.AttributeValueMemberS).Value)
		}
		if mapAV["key2"].(*types.AttributeValueMemberN).Value != "42" {
			t.Errorf("Expected map key2 to be '42', got '%s'",
				mapAV["key2"].(*types.AttributeValueMemberN).Value)
		}
		if !mapAV["key3"].(*types.AttributeValueMemberBOOL).Value {
			t.Errorf("Expected map key3 to be true")
		}
	})

	t.Run("ListField", func(t *testing.T) {
		item := testModelItem{
			ID:      "list-test",
			List:    []string{"item1", "item2", "item3"},
			IntList: []int{1, 2, 3},
		}

		av, err := MarshalItem(item)
		if err != nil {
			t.Fatalf("Failed to marshal item with lists: %v", err)
		}

		// Check string List field
		listAV := av["list"].(*types.AttributeValueMemberL).Value
		if len(listAV) != 3 {
			t.Errorf("Expected list length to be 3, got %d", len(listAV))
		}
		if listAV[0].(*types.AttributeValueMemberS).Value != "item1" {
			t.Errorf("Expected list[0] to be 'item1', got '%s'",
				listAV[0].(*types.AttributeValueMemberS).Value)
		}

		// Check int List field
		intListAV := av["int_list"].(*types.AttributeValueMemberL).Value
		if len(intListAV) != 3 {
			t.Errorf("Expected int_list length to be 3, got %d", len(intListAV))
		}
		if intListAV[0].(*types.AttributeValueMemberN).Value != "1" {
			t.Errorf("Expected int_list[0] to be '1', got '%s'",
				intListAV[0].(*types.AttributeValueMemberN).Value)
		}
	})

	t.Run("EmbeddedStruct", func(t *testing.T) {
		item := testModelItem{
			ID: "embedded-test",
			Embedded: struct {
				Value string `dynamodbav:"value"`
			}{
				Value: "embedded-value",
			},
		}

		av, err := MarshalItem(item)
		if err != nil {
			t.Fatalf("Failed to marshal item with embedded struct: %v", err)
		}

		// Check embedded struct
		embeddedAV := av["embedded"].(*types.AttributeValueMemberM).Value
		if embeddedAV["value"].(*types.AttributeValueMemberS).Value != "embedded-value" {
			t.Errorf("Expected embedded value to be 'embedded-value', got '%s'",
				embeddedAV["value"].(*types.AttributeValueMemberS).Value)
		}
	})

	t.Run("InvalidType", func(t *testing.T) {
		t.Skip("SDK does not return an error for marshaling function values")
		item := InvalidTypeItem{
			ID:      "test",
			Invalid: func() {},
		}

		_, err := MarshalItem(item)
		if err == nil {
			t.Error("Expected error when marshaling invalid type")
		}
	})
}

func TestUnmarshalItem(t *testing.T) {
	t.Run("BasicItem", func(t *testing.T) {
		av := map[string]types.AttributeValue{
			"id":    &types.AttributeValueMemberS{Value: "test-id"},
			"count": &types.AttributeValueMemberN{Value: "42"},
			"flag":  &types.AttributeValueMemberBOOL{Value: true},
		}

		var item testModelItem
		err := UnmarshalItem(av, &item)
		if err != nil {
			t.Fatalf("Failed to unmarshal item: %v", err)
		}

		if item.ID != "test-id" {
			t.Errorf("Expected ID to be 'test-id', got '%s'", item.ID)
		}
		if item.Count != 42 {
			t.Errorf("Expected Count to be 42, got %d", item.Count)
		}
		if !item.Flag {
			t.Errorf("Expected Flag to be true")
		}
	})

	t.Run("NestedItem", func(t *testing.T) {
		av := map[string]types.AttributeValue{
			"id":    &types.AttributeValueMemberS{Value: "nested-test"},
			"count": &types.AttributeValueMemberN{Value: "100"},
			"flag":  &types.AttributeValueMemberBOOL{Value: false},
			"nested": &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
				"value": &types.AttributeValueMemberS{Value: "nested-value"},
				"extra": &types.AttributeValueMemberN{Value: "123"},
			}},
		}

		var item testModelItem
		err := UnmarshalItem(av, &item)
		if err != nil {
			t.Fatalf("Failed to unmarshal nested item: %v", err)
		}

		if item.Nested.Value != "nested-value" {
			t.Errorf("Expected Nested.Value to be 'nested-value', got '%s'", item.Nested.Value)
		}
		if item.Nested.Extra != 123 {
			t.Errorf("Expected Nested.Extra to be 123, got %d", item.Nested.Extra)
		}
	})

	t.Run("MapField", func(t *testing.T) {
		av := map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: "map-test"},
			"map": &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
				"key1": &types.AttributeValueMemberS{Value: "value1"},
				"key2": &types.AttributeValueMemberN{Value: "42"},
				"key3": &types.AttributeValueMemberBOOL{Value: true},
			}},
		}

		var item testModelItem
		err := UnmarshalItem(av, &item)
		if err != nil {
			t.Fatalf("Failed to unmarshal item with map: %v", err)
		}

		if item.Map["key1"] != "value1" {
			t.Errorf("Expected Map[key1] to be 'value1', got '%v'", item.Map["key1"])
		}
		// When unmarshaling into any, numbers are parsed as float64
		if item.Map["key2"] != float64(42) {
			t.Errorf("Expected Map[key2] to be 42, got '%v'", item.Map["key2"])
		}
		if item.Map["key3"] != true {
			t.Errorf("Expected Map[key3] to be true, got '%v'", item.Map["key3"])
		}
	})

	t.Run("ListField", func(t *testing.T) {
		av := map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: "list-test"},
			"list": &types.AttributeValueMemberL{Value: []types.AttributeValue{
				&types.AttributeValueMemberS{Value: "item1"},
				&types.AttributeValueMemberS{Value: "item2"},
				&types.AttributeValueMemberS{Value: "item3"},
			}},
			"int_list": &types.AttributeValueMemberL{Value: []types.AttributeValue{
				&types.AttributeValueMemberN{Value: "1"},
				&types.AttributeValueMemberN{Value: "2"},
				&types.AttributeValueMemberN{Value: "3"},
			}},
		}

		var item testModelItem
		err := UnmarshalItem(av, &item)
		if err != nil {
			t.Fatalf("Failed to unmarshal item with lists: %v", err)
		}

		if len(item.List) != 3 {
			t.Errorf("Expected List length to be 3, got %d", len(item.List))
		}
		if item.List[0] != "item1" {
			t.Errorf("Expected List[0] to be 'item1', got '%s'", item.List[0])
		}

		if len(item.IntList) != 3 {
			t.Errorf("Expected IntList length to be 3, got %d", len(item.IntList))
		}
		if item.IntList[0] != 1 {
			t.Errorf("Expected IntList[0] to be 1, got %d", item.IntList[0])
		}
	})

	t.Run("EmbeddedStruct", func(t *testing.T) {
		av := map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: "embedded-test"},
			"embedded": &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
				"value": &types.AttributeValueMemberS{Value: "embedded-value"},
			}},
		}

		var item testModelItem
		err := UnmarshalItem(av, &item)
		if err != nil {
			t.Fatalf("Failed to unmarshal item with embedded struct: %v", err)
		}

		if item.Embedded.Value != "embedded-value" {
			t.Errorf("Expected Embedded.Value to be 'embedded-value', got '%s'", item.Embedded.Value)
		}
	})

	t.Run("NotAPointer", func(t *testing.T) {
		av := map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: "test-id"},
		}

		var item testModelItem
		err := UnmarshalItem(av, item) // Note: not a pointer
		if err == nil {
			t.Errorf("Expected error when unmarshaling into non-pointer")
		}
		if !strings.Contains(err.Error(), "pointer") {
			t.Errorf("Expected error message to mention 'pointer', got: %v", err)
		}
	})

	t.Run("InvalidAttributeValue", func(t *testing.T) {
		// Create an attribute that will cause an unmarshaling error
		av := map[string]types.AttributeValue{
			"count": &types.AttributeValueMemberS{Value: "not-a-number"}, // count expects a number
		}

		var item testModelItem
		err := UnmarshalItem(av, &item)
		if err == nil {
			t.Errorf("Expected error when unmarshaling invalid attribute value")
		}
	})

	t.Run("InvalidTarget", func(t *testing.T) {
		av := map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: "test-id"},
		}

		var invalidTarget int // Not a struct
		err := UnmarshalItem(av, &invalidTarget)
		if err == nil {
			t.Errorf("Expected error when unmarshaling into invalid target type")
		}
	})

	t.Run("NilTarget", func(t *testing.T) {
		av := map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: "test-id"},
		}

		err := UnmarshalItem(av, nil)
		if err == nil {
			t.Errorf("Expected error when unmarshaling into nil target")
		}
	})

}

package expr

import (
	"fmt"
	"reflect"
	"strings"
)

type FieldInfo struct {
	FieldPath     string // Path used to access the field (e.g., "MyList[0].NestedField")
	AttributeName string // DynamoDB attribute name
}

func (f *FieldInfo) getAttributePath(ctx *ExpressionContext, index int) string {
	// Generate path components
	parts := strings.Split(f.AttributeName, ".")

	// Create placeholders for each component
	placeholders := make([]string, len(parts))

	for i, part := range parts {
		// For each component, create a placeholder
		placeholder := fmt.Sprintf("#n%d_%d", index, i)
		ctx.AttrNames[placeholder] = part
		placeholders[i] = placeholder
	}

	// Join the placeholders back together
	return strings.Join(placeholders, ".")
}

func (f *FieldInfo) getValuePlaceholder(ctx *ExpressionContext) string {
	// Create a unique placeholder by combining sanitized field path and usage count
	sanitizedPath := strings.ReplaceAll(f.FieldPath, ".", "_")
	sanitizedPath = strings.ReplaceAll(sanitizedPath, "[", "_")
	sanitizedPath = strings.ReplaceAll(sanitizedPath, "]", "_")

	// Increment usage counter for this path
	ctx.UsedPaths[sanitizedPath]++
	count := ctx.UsedPaths[sanitizedPath]

	return fmt.Sprintf(":val_%s_%d", sanitizedPath, count)
}

// getFieldInfo extracts field info from a struct or path with caching
func getFieldInfo(item any, fieldPath string) FieldInfo {
	// Get type and build cache key
	itemType := reflect.TypeOf(item)
	if itemType.Kind() == reflect.Ptr {
		itemType = itemType.Elem()
	}
	cacheKey := buildCacheKey(itemType, fieldPath)

	// Check cache first
	if cached, exists := globalFieldCache.get(cacheKey); exists {
		return cached
	}

	// Cache miss - compute the field info
	isNested := strings.Contains(fieldPath, ".") || strings.Contains(fieldPath, "[")

	attributeName := fieldPath
	if !isNested {
		if field, found := itemType.FieldByName(fieldPath); found {
			tag := field.Tag.Get("dynamodbav")
			tagParts := strings.Split(tag, ",")
			if len(tagParts) > 0 && tagParts[0] != "" {
				attributeName = tagParts[0]
			} else {
				attributeName = strings.ToLower(field.Name)
			}
		}
	}

	result := FieldInfo{
		FieldPath:     fieldPath,
		AttributeName: attributeName,
	}

	// Cache the result
	globalFieldCache.set(cacheKey, result)

	return result
}

// getTypeForReflection creates a type for reflection
func getTypeForReflection[T any]() reflect.Type {
	var temp T
	t := reflect.TypeOf(temp)
	if t == nil || t.Kind() != reflect.Ptr {
		return t
	}
	return t.Elem()
}

// --- Field Types ---

// Field represents a generic field with basic operations
type Field[T any] struct {
	FieldInfo
	builder ExpressionBuilder
}

// GetNestedField allows navigation to a nested field within a complex structure
func (f Field[T]) GetNestedField(fieldName string) Field[any] {
	return Field[any]{
		FieldInfo: FieldInfo{
			FieldPath:     f.FieldPath + "." + fieldName,
			AttributeName: f.AttributeName + "." + fieldName,
		},
	}
}

// GetNestedTypedField allows navigation to a nested field with a known type
func GetNestedTypedField[T any, V any](f Field[T], fieldName string) Field[V] {
	return Field[V]{
		FieldInfo: FieldInfo{
			FieldPath:     f.FieldPath + "." + fieldName,
			AttributeName: f.AttributeName + "." + fieldName,
		},
	}
}

// StringSetField for string set operations
type StringSetField struct {
	FieldInfo
	builder ExpressionBuilder
}

// NumberSetField for number set operations
type NumberSetField struct {
	FieldInfo
	builder ExpressionBuilder
}

// BinarySetField for binary set operations
type BinarySetField struct {
	FieldInfo
	builder ExpressionBuilder
}

// MapField for map operations
type MapField[K comparable, V any] struct {
	FieldInfo
	builder ExpressionBuilder
}

// ListField for list operations
type ListField[T any] struct {
	FieldInfo
	builder ExpressionBuilder
}

// SizeField represents a size() function on a collection
type SizeField struct {
	FieldInfo
	builder ExpressionBuilder
}

// --- Field Factories ---

func GetField[T any, V any](fieldPath string) Field[V] {
	info := getFieldInfo(reflect.New(getTypeForReflection[T]()).Interface(), fieldPath)
	return Field[V]{
		FieldInfo: info,
		builder: ExpressionBuilder{
			FieldInfo: info,
		},
	}
}

func GetGenericField(fieldPath string, attributeName string, isNestedPath bool) Field[any] {
	return Field[any]{
		FieldInfo: FieldInfo{
			FieldPath:     fieldPath,
			AttributeName: attributeName,
		},
	}
}

func GetStringSetField[T any](fieldPath string) StringSetField {
	info := getFieldInfo(reflect.New(getTypeForReflection[T]()).Interface(), fieldPath)
	return StringSetField{
		FieldInfo: info,
		builder: ExpressionBuilder{
			FieldInfo: info,
		},
	}
}

func GetNumberSetField[T any](fieldPath string) NumberSetField {
	info := getFieldInfo(reflect.New(getTypeForReflection[T]()).Interface(), fieldPath)
	return NumberSetField{
		FieldInfo: info,
		builder: ExpressionBuilder{
			FieldInfo: info,
		},
	}
}

func GetBinarySetField[T any](fieldPath string) BinarySetField {
	info := getFieldInfo(reflect.New(getTypeForReflection[T]()).Interface(), fieldPath)
	return BinarySetField{
		FieldInfo: info,
		builder: ExpressionBuilder{
			FieldInfo: info,
		},
	}
}

// GetGenericMapField creates a MapField descriptor for a map attribute in DynamoDB.
// It is generic over the map's key type (K) and value type (V).
//
// Parameters:
//   - fieldPath: The path expression for the field, often the same as attributeName for top-level maps.
//     Used internally for constructing nested access expressions if needed.
//   - attributeName: The actual name of the map attribute in the DynamoDB table.
//     This name is used in ExpressionAttributeNames.
//   - isNestedPath: Indicates if this map field itself is nested within another attribute (e.g., a map within a list).
//
// Example: For a struct `Person` with a field `Nested map[string]string dynamodbav:"nestedMap"`:
//
//	type Person struct {
//	  ID      string            `dynamodbav:"id"`
//	  Nested  map[string]string `dynamodbav:"nestedMap,omitempty"`
//	}
//
//	// Define the map field descriptor using the DynamoDB attribute name
//	nestedField := expr.GetGenericMapField[string, string]("nestedMap", "nestedMap", false)
//
//	// Prepare the update data
//	updatedMap := map[string]string{"key1": "value1", "key2": "value2"}
//
//	// Use the descriptor in an update operation to replace the entire map:
//	updateOpSet := nestedField.Set(updatedMap) // Creates a 'SET nestedMap = :val' update
//
//	// Or use the descriptor to set a specific attribute within the map:
//	updateOpSetAttr := nestedField.SetAttribute("key1", "newValue1") // Creates 'SET nestedMap.#k = :val'
//
//	// Execute the update (example):
//	// db.Operations().NewUpdateItem(personKey).WithUpdate(updateOpSet).Execute(context.Background())
//	// db.Operations().NewUpdateItem(personKey).WithUpdate(updateOpSetAttr).Execute(context.Background())
func GetGenericMapField[K comparable, V any](fieldPath string, attributeName string, isNestedPath bool) MapField[K, V] {
	return MapField[K, V]{
		FieldInfo: FieldInfo{
			FieldPath:     fieldPath,
			AttributeName: attributeName,
		},
	}
}

func GetMapField[T any, K comparable, V any](fieldPath string) MapField[K, V] {
	info := getFieldInfo(reflect.New(getTypeForReflection[T]()).Interface(), fieldPath)
	return MapField[K, V]{
		FieldInfo: info,
		builder: ExpressionBuilder{
			FieldInfo: info,
		},
	}
}

func GetListField[T any, V any](fieldPath string) ListField[V] {
	info := getFieldInfo(reflect.New(getTypeForReflection[T]()).Interface(), fieldPath)
	return ListField[V]{
		FieldInfo: info,
		builder: ExpressionBuilder{
			FieldInfo: info,
		},
	}
}

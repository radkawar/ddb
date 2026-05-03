package schema

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

// Test constants
const (
	UserNS  = "user"
	EmptyNS = ""
	TestKey = "user#john#doe"
)

func TestNamespaceError(t *testing.T) {
	// Test error validation
	key := NewKey(UserNS, "123")
	err := ValidateNamespace(key, "post")

	if err == nil {
		t.Error("Expected error for mismatched namespace, got nil")
	}

	// Check that it returns ErrInvalidNamespace
	if !errors.Is(err, ErrInvalidNamespace) {
		t.Errorf("Expected ErrInvalidNamespace, got %v", err)
	}

	// Check error message
	expectedMsg := "invalid namespace: expected post, got user"
	if err.Error() != expectedMsg {
		t.Errorf("Error message mismatch. Got: %s, Want: %s", err.Error(), expectedMsg)
	}
}

func TestNewKey(t *testing.T) {
	t.Run("WithNoValues", func(t *testing.T) {
		key := NewKey(UserNS)
		if string(key) != "user" {
			t.Errorf("Key mismatch. Got: %s, Want: user", key)
		}
	})

	t.Run("WithSingleValue", func(t *testing.T) {
		key := NewKey(UserNS, "john")
		if string(key) != "user#john" {
			t.Errorf("Key mismatch. Got: %s, Want: user#john", key)
		}
	})

	t.Run("WithMultipleValues", func(t *testing.T) {
		key := NewKey(UserNS, "john", "doe", "123")
		if string(key) != "user#john#doe#123" {
			t.Errorf("Key mismatch. Got: %s, Want: user#john#doe#123", key)
		}
	})

	t.Run("WithEmptyNamespace", func(t *testing.T) {
		key := NewKey(EmptyNS, "value")
		if string(key) != "#value" {
			t.Errorf("Key mismatch. Got: %s, Want: #value", key)
		}
	})
}

func TestSplitKey(t *testing.T) {
	t.Run("EmptyKey", func(t *testing.T) {
		ns, value := SplitKey(Empty)
		if ns != EmptyNS || value != "" {
			t.Errorf("Split result mismatch. Got: ns=%s, value=%s, Want: ns=, value=", ns, value)
		}
	})

	t.Run("NamespaceOnly", func(t *testing.T) {
		ns, value := SplitKey("user")
		if ns != UserNS || value != "" {
			t.Errorf("Split result mismatch. Got: ns=%s, value=%s, Want: ns=user, value=", ns, value)
		}
	})

	t.Run("WithSingleValue", func(t *testing.T) {
		ns, value := SplitKey("user#john")
		if ns != UserNS || value != "john" {
			t.Errorf("Split result mismatch. Got: ns=%s, value=%s, Want: ns=user, value=john", ns, value)
		}
	})

	t.Run("WithMultipleValues", func(t *testing.T) {
		ns, value := SplitKey("user#john#doe")
		if ns != UserNS || value != "john#doe" {
			t.Errorf("Split result mismatch. Got: ns=%s, value=%s, Want: ns=user, value=john#doe", ns, value)
		}
	})

	t.Run("MethodWrapper", func(t *testing.T) {
		// Test that the method wrapper for Key.SplitKey works as expected
		key := "user#john#doe"
		ns, value := SplitKey(key)
		if ns != UserNS || value != "john#doe" {
			t.Errorf("Method split result mismatch. Got: ns=%s, value=%s, Want: ns=user, value=john#doe", ns, value)
		}
	})
}

func TestKeyNamespace(t *testing.T) {
	t.Run("EmptyKey", func(t *testing.T) {
		ns := NamespaceOf(Empty)
		if ns != EmptyNS {
			t.Errorf("Namespace mismatch. Got: %s, Want: ", ns)
		}
	})

	t.Run("NonEmptyKey", func(t *testing.T) {
		ns := NamespaceOf(TestKey)
		if ns != UserNS {
			t.Errorf("Namespace mismatch. Got: %s, Want: user", ns)
		}
	})
}

func TestKeyValue(t *testing.T) {
	t.Run("EmptyKey", func(t *testing.T) {
		value := ValueOf(Empty)
		if value != "" {
			t.Errorf("Value mismatch. Got: %s, Want: ", value)
		}
	})

	t.Run("NamespaceOnly", func(t *testing.T) {
		value := ValueOf("user")
		if value != "" {
			t.Errorf("Value mismatch. Got: %s, Want: ", value)
		}
	})

	t.Run("WithValue", func(t *testing.T) {
		value := ValueOf(TestKey)
		if value != "john#doe" {
			t.Errorf("Value mismatch. Got: %s, Want: john#doe", value)
		}
	})
}

func TestKeyValues(t *testing.T) {
	t.Run("EmptyKey", func(t *testing.T) {
		values := ValuesOf(Empty)
		if values != nil {
			t.Errorf("Values mismatch. Got: %v, Want: nil", values)
		}
	})

	t.Run("NamespaceOnly", func(t *testing.T) {
		values := ValuesOf("user")
		if values != nil {
			t.Errorf("Values mismatch. Got: %v, Want: nil", values)
		}
	})

	t.Run("WithSingleValue", func(t *testing.T) {
		values := ValuesOf("user#john")
		expectedValues := []string{"john"}
		if !reflect.DeepEqual(values, expectedValues) {
			t.Errorf("Values mismatch. Got: %v, Want: %v", values, expectedValues)
		}
	})

	t.Run("WithMultipleValues", func(t *testing.T) {
		values := ValuesOf(TestKey)
		expectedValues := []string{"john", "doe"}
		if !reflect.DeepEqual(values, expectedValues) {
			t.Errorf("Values mismatch. Got: %v, Want: %v", values, expectedValues)
		}
	})
}

func TestKeyIsEmpty(t *testing.T) {
	t.Run("EmptyKey", func(t *testing.T) {
		if !IsEmpty(Empty) {
			t.Error("IsEmpty should return true for empty key")
		}
	})

	t.Run("NonEmptyKey", func(t *testing.T) {
		if IsEmpty(TestKey) {
			t.Error("IsEmpty should return false for non-empty key")
		}
	})
}

func TestKeyString(t *testing.T) {
	t.Run("EmptyKey", func(t *testing.T) {
		str := Empty
		if str != "" {
			t.Errorf("String mismatch. Got: %s, Want: ", str)
		}
	})

	t.Run("NonEmptyKey", func(t *testing.T) {
		str := TestKey
		if str != "user#john#doe" {
			t.Errorf("String mismatch. Got: %s, Want: user#john#doe", str)
		}
	})
}

func TestKeyMarshalJSON(t *testing.T) {
	t.Run("EmptyKey", func(t *testing.T) {
		data, err := json.Marshal(Empty)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if string(data) != `""` {
			t.Errorf("Marshal result mismatch. Got: %s, Want: \"\"", string(data))
		}
	})

	t.Run("NonEmptyKey", func(t *testing.T) {
		data, err := json.Marshal(TestKey)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if string(data) != `"user#john#doe"` {
			t.Errorf("Marshal result mismatch. Got: %s, Want: \"user#john#doe\"", string(data))
		}
	})
}

func TestKeyUnmarshalJSON(t *testing.T) {
	t.Run("EmptyKey", func(t *testing.T) {
		var key string
		err := json.Unmarshal([]byte(`""`), &key)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if key != Empty {
			t.Errorf("Unmarshal result mismatch. Got: %s, Want: ", key)
		}
	})

	t.Run("NonEmptyKey", func(t *testing.T) {
		var key string
		err := json.Unmarshal([]byte(`"user#john#doe"`), &key)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if key != TestKey {
			t.Errorf("Unmarshal result mismatch. Got: %s, Want: user#john#doe", key)
		}
	})

	t.Run("FullJsonUnmarshal", func(t *testing.T) {
		// Test in a complete JSON context
		type TestStruct struct {
			ID string `json:"id"`
		}

		jsonData := []byte(`{"id": "user#john#doe"}`)
		var test TestStruct

		err := json.Unmarshal(jsonData, &test)
		if err != nil {
			t.Fatalf("Unexpected error in JSON unmarshal: %v", err)
		}

		if test.ID != TestKey {
			t.Errorf("JSON unmarshal result mismatch. Got: %s, Want: user#john#doe", test.ID)
		}
	})
}

func TestValidateNamespace(t *testing.T) {
	t.Run("MatchingNamespace", func(t *testing.T) {
		err := ValidateNamespace(TestKey, UserNS)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
	})

	t.Run("MismatchedNamespace", func(t *testing.T) {
		err := ValidateNamespace(TestKey, "post")
		if err == nil {
			t.Error("Expected error for mismatched namespace, got nil")
		}

		// Check that it returns ErrInvalidNamespace
		if !errors.Is(err, ErrInvalidNamespace) {
			t.Errorf("Expected ErrInvalidNamespace, got %v", err)
		}

		// Verify error message contains expected and actual namespaces
		if !strings.Contains(err.Error(), "post") || !strings.Contains(err.Error(), "user") {
			t.Errorf("Error message should contain both namespaces, got: %s", err.Error())
		}
	})

	t.Run("EmptyKey", func(t *testing.T) {
		err := ValidateNamespace(Empty, UserNS)
		if err == nil {
			t.Error("Expected error for empty key, got nil")
		}
	})
}

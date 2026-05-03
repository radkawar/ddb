package schema

import (
	"errors"
	"fmt"
	"strings"
)

// ErrInvalidNamespace is returned when a namespace validation fails
var ErrInvalidNamespace = errors.New("invalid namespace")

// Empty Key
const (
	Empty = ""
)

// NewKey creates a new DynamoDB key with the given namespace and values.
// Values are joined with '#' separator.
// Example: NewKey(ArticleNS, "neumann", "theory_of_set") -> "article#neumann#theory_of_set"
func NewKey(ns string, values ...string) string {
	if len(values) == 0 {
		return ns
	}
	return fmt.Sprintf("%s#%s", ns, strings.Join(values, "#"))
}

func SplitKey(k string) (ns string, value string) {
	if len(k) == 0 {
		return "", ""
	}

	parts := strings.SplitN(string(k), "#", 2)
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], parts[1]
}

// Namespace returns the namespace part of the key
func NamespaceOf(k string) string {
	ns, _ := SplitKey(k)
	return ns
}

// Value returns the value part of the key
func ValueOf(k string) string {
	_, value := SplitKey(k)
	return value
}

// Values returns all parts of the key after the namespace
func ValuesOf(k string) []string {
	_, value := SplitKey(k)
	if value == "" {
		return nil
	}
	return strings.Split(value, "#")
}

// IsEmpty checks if the key is empty
func IsEmpty(k string) bool {
	return len(k) == 0
}

// ValidateNamespace checks if the key belongs to the expected namespace
func ValidateNamespace(k string, expected string) error {
	if ns := NamespaceOf(k); ns != expected {
		return fmt.Errorf("%w: expected %s, got %s", ErrInvalidNamespace, expected, ns)
	}
	return nil
}

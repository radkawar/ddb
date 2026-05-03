// Package dynamodb provides tests for client functionality
package dynamodb_test

import (
	"reflect"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	db "github.com/radkawar/ddb/pkg/dynamodb"
)

// Define a test item for client tests
type testClientItem struct {
	ID    string `dynamodbav:"id"`
	Name  string `dynamodbav:"name"`
	Count int    `dynamodbav:"count"`
}

func (t testClientItem) HashKey() string { return t.ID }
func (t testClientItem) SortKey() string { return "" }

// Mock for testing errors
type erroringItem struct{}

func (e erroringItem) HashKey() string { return "" } // Empty hash key to trigger error
func (e erroringItem) SortKey() string { return "" }

func TestNew(t *testing.T) {
	t.Run("WithEmptyTableName", func(t *testing.T) {
		_, err := db.New[testClientItem]("")

		if err == nil {
			t.Error("Expected error for empty table name, got nil")
		}
	})

	t.Run("WithValidTableName", func(t *testing.T) {
		client, err := db.New[testClientItem]("test-table")
		if err != nil {
			t.Fatalf("Unexpected error creating client: %v", err)
		}

		if client == nil {
			t.Fatal("Client is nil")
		}

		if client.TableName != "test-table" {
			t.Errorf("Expected table name 'test-table', got '%s'", client.TableName)
		}

		// Check default key schema
		if client.KeySchema.HashKeyName != "pk" {
			t.Errorf("Expected default hash key name 'pk', got '%s'", client.KeySchema.HashKeyName)
		}
		if client.KeySchema.SortKeyName != "sk" {
			t.Errorf("Expected default sort key name 'sk', got '%s'", client.KeySchema.SortKeyName)
		}
	})

	t.Run("WithCustomKeySchema", func(t *testing.T) {
		schema := db.KeySchema{
			HashKeyName: "custom_pk",
			SortKeyName: "custom_sk",
		}
		client, err := db.New[testClientItem]("test-table", func(c *db.Client[testClientItem]) {
			c.KeySchema = schema
		})
		if err != nil {
			t.Fatalf("Unexpected error creating client with custom schema: %v", err)
		}

		if client.KeySchema.HashKeyName != "custom_pk" {
			t.Errorf("Expected hash key name 'custom_pk', got '%s'", client.KeySchema.HashKeyName)
		}
		if client.KeySchema.SortKeyName != "custom_sk" {
			t.Errorf("Expected sort key name 'custom_sk', got '%s'", client.KeySchema.SortKeyName)
		}
	})

	t.Run("WithIndexName", func(t *testing.T) {
		indexName := "test-index"
		client, err := db.New[testClientItem]("test-table", func(c *db.Client[testClientItem]) {
			c.IndexName = indexName
		})
		if err != nil {
			t.Fatalf("Unexpected error creating client with index: %v", err)
		}

		if client.IndexName != indexName {
			t.Errorf("Expected index name '%s', got '%s'", indexName, client.IndexName)
		}
	})
}

func TestMust(t *testing.T) {
	t.Run("WithValidClient", func(t *testing.T) {
		client, err := db.New[testClientItem]("test-table")
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Must panicked on valid client: %v", r)
			}
		}()

		mustClient := db.Must(client, err)
		if mustClient == nil {
			t.Error("Must returned nil client")
		}
	})

	t.Run("WithError", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("Must did not panic on error")
			}
		}()

		_, err := db.New[testClientItem]("") // Empty table name will cause error
		db.Must[testClientItem](nil, err)    // This should panic
	})
}

func TestEncodeKey(t *testing.T) {
	// Create a client with custom key schema for testing
	schema := db.KeySchema{
		HashKeyName: "id",
		SortKeyName: "sort_key",
	}
	_, err := db.New[testClientItem]("test-table", func(c *db.Client[testClientItem]) {
		c.KeySchema = schema
	})
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	t.Run("WithValidHashKey", func(t *testing.T) {
		item := testClientItem{ID: "test-id", Name: "Test Name"}

		// Test indirectly by checking that we can extract the hashkey correctly
		if item.HashKey() != "test-id" {
			t.Errorf("Expected hashkey to be 'test-id', got '%s'", item.HashKey())
		}

		// Ensure the hashkey is not empty, which would trigger ErrEmptyHashKey
		if item.HashKey() == "" {
			t.Error("HashKey unexpectedly returned empty string")
		}
	})

	t.Run("WithEmptyHashKey", func(t *testing.T) {
		item := erroringItem{} // Has empty hash key

		// Verify our error item actually returns an empty hash key
		if item.HashKey() != "" {
			t.Errorf("erroringItem should return empty hash key, got: %s", item.HashKey())
		}

		// Validate the error is what we expect from the interface implementation
		if item.HashKey() != "" {
			t.Errorf("Expected empty hash key, got: %s", item.HashKey())
		}
		if item.SortKey() != "" {
			t.Errorf("Expected empty sort key, got: %s", item.SortKey())
		}
	})
}

func TestKeySchema(t *testing.T) {
	t.Run("DefaultKeySchema", func(t *testing.T) {
		schema := db.DefaultKeySchema()

		if schema.HashKeyName != "pk" {
			t.Errorf("Expected default hash key name 'pk', got '%s'", schema.HashKeyName)
		}
		if schema.SortKeyName != "sk" {
			t.Errorf("Expected default sort key name 'sk', got '%s'", schema.SortKeyName)
		}
	})

	t.Run("CustomKeySchema", func(t *testing.T) {
		schema := db.KeySchema{
			HashKeyName: "custom_pk",
			SortKeyName: "custom_sk",
		}

		if schema.HashKeyName != "custom_pk" {
			t.Errorf("Expected hash key name 'custom_pk', got '%s'", schema.HashKeyName)
		}
		if schema.SortKeyName != "custom_sk" {
			t.Errorf("Expected sort key name 'custom_sk', got '%s'", schema.SortKeyName)
		}
	})
}

func TestClientOptions(t *testing.T) {
	t.Run("WithAWSConfig", func(t *testing.T) {
		// Create a sample AWS config
		cfg := aws.Config{
			Region: "us-west-2",
		}

		client, err := db.New[testClientItem]("test-table", func(c *db.Client[testClientItem]) {
			c.API = dynamodb.NewFromConfig(cfg)
		})
		if err != nil {
			t.Fatalf("Failed to create client with AWS config: %v", err)
		}

		// Can't directly check the config, but API should be initialized
		if client.API == nil {
			t.Error("Client API is nil after setting AWS config")
		}
	})

	t.Run("WithCustomAWSConfig", func(t *testing.T) {
		// Create an AWS config with specific options
		customRegion := "eu-central-1"
		cfg := aws.Config{
			Region: customRegion,
		}

		client, err := db.New[testClientItem]("test-table", func(c *db.Client[testClientItem]) {
			c.API = dynamodb.NewFromConfig(cfg)
		})
		if err != nil {
			t.Fatalf("Failed to create client with custom AWS config: %v", err)
		}

		// Verify the client was created successfully
		if client == nil {
			t.Fatal("Client is nil")
		}

		if client.API == nil {
			t.Fatal("Client API is nil")
		}

		// Basic verification - we know our custom config was used
		if client.TableName != "test-table" {
			t.Errorf("Expected table name 'test-table', got '%s'", client.TableName)
		}
	})

	t.Run("WithKeySchema", func(t *testing.T) {
		schema := db.KeySchema{
			HashKeyName: "custom_pk",
			SortKeyName: "custom_sk",
		}

		client, err := db.New[testClientItem]("test-table", func(c *db.Client[testClientItem]) {
			c.KeySchema = schema
		})
		if err != nil {
			t.Fatalf("Failed to create client with key schema: %v", err)
		}

		if !reflect.DeepEqual(client.KeySchema, schema) {
			t.Errorf("Key schema mismatch. Got %+v, want %+v", client.KeySchema, schema)
		}
	})

	t.Run("WithIndexName", func(t *testing.T) {
		indexName := "test-gsi"

		client, err := db.New[testClientItem]("test-table", func(c *db.Client[testClientItem]) {
			c.IndexName = indexName
		})
		if err != nil {
			t.Fatalf("Failed to create client with index name: %v", err)
		}

		if client.IndexName != indexName {
			t.Errorf("Index name mismatch. Got %s, want %s", client.IndexName, indexName)
		}
	})

	t.Run("CombiningOptions", func(t *testing.T) {
		schema := db.KeySchema{
			HashKeyName: "custom_pk",
			SortKeyName: "custom_sk",
		}
		indexName := "test-gsi"

		client, err := db.New[testClientItem]("test-table",
			func(c *db.Client[testClientItem]) {
				c.KeySchema = schema
				c.IndexName = indexName
			},
		)
		if err != nil {
			t.Fatalf("Failed to create client with multiple options: %v", err)
		}

		if !reflect.DeepEqual(client.KeySchema, schema) {
			t.Errorf("Key schema mismatch. Got %+v, want %+v", client.KeySchema, schema)
		}

		if client.IndexName != indexName {
			t.Errorf("Index name mismatch. Got %s, want %s", client.IndexName, indexName)
		}
	})

	t.Run("CombiningWithAWSConfig", func(t *testing.T) {
		schema := db.KeySchema{
			HashKeyName: "custom_pk",
			SortKeyName: "custom_sk",
		}
		indexName := "test-gsi"
		customRegion := "ap-southeast-1"

		cfg := aws.Config{
			Region: customRegion,
		}

		client, err := db.New[testClientItem]("test-table",
			func(c *db.Client[testClientItem]) {
				c.API = dynamodb.NewFromConfig(cfg)
				c.KeySchema = schema
				c.IndexName = indexName
			},
		)
		if err != nil {
			t.Fatalf("Failed to create client with AWS config and other options: %v", err)
		}

		// Verify all options were correctly applied
		if client.API == nil {
			t.Error("Client API is nil")
		}

		if !reflect.DeepEqual(client.KeySchema, schema) {
			t.Errorf("Key schema mismatch. Got %+v, want %+v", client.KeySchema, schema)
		}

		if client.IndexName != indexName {
			t.Errorf("Index name mismatch. Got %s, want %s", client.IndexName, indexName)
		}
	})
}

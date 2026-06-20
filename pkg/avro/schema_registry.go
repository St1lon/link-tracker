package avro

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/riferrei/srclient"
)

var (
	errSchemaSubjectEmpty  = errors.New("schema subject is empty")
	errSchemaBodyEmpty     = errors.New("schema body is empty")
	errInvalidRegisteredID = errors.New("schema-registry returned invalid schema id")
	errSchemaIDPositive    = errors.New("schema id must be positive")
	errEmptySchema         = errors.New("schema-registry returned empty schema")
)

type SchemaRegistryClient struct {
	client *srclient.SchemaRegistryClient

	mu         sync.RWMutex
	idsBySubj  map[string]int
	schemaByID map[int]string
}

func NewSchemaRegistryClient(baseURL string) *SchemaRegistryClient {
	url := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if url == "" {
		url = "http://127.0.0.1:8088"
	}
	return &SchemaRegistryClient{
		client:     srclient.CreateSchemaRegistryClient(url),
		idsBySubj:  make(map[string]int),
		schemaByID: make(map[int]string),
	}
}

func TopicValueSubject(topic string) string {
	topic = strings.TrimSpace(topic)
	if topic == "" {
		return "-value"
	}
	return topic + "-value"
}

func (c *SchemaRegistryClient) RegisterSchema(ctx context.Context, subject, schema string) (int, error) {
	_ = ctx
	subject = strings.TrimSpace(subject)
	schema = strings.TrimSpace(schema)
	if subject == "" {
		return 0, errSchemaSubjectEmpty
	}
	if schema == "" {
		return 0, errSchemaBodyEmpty
	}

	c.mu.RLock()
	if id, ok := c.idsBySubj[subject]; ok {
		c.mu.RUnlock()
		return id, nil
	}
	c.mu.RUnlock()

	registered, err := c.client.CreateSchema(subject, schema, srclient.Avro)
	if err != nil {
		return 0, fmt.Errorf("register schema in schema-registry: %w", err)
	}
	if registered == nil || registered.ID() <= 0 {
		return 0, errInvalidRegisteredID
	}

	id := registered.ID()
	c.mu.Lock()
	c.idsBySubj[subject] = id
	c.schemaByID[id] = schema
	c.mu.Unlock()
	return id, nil
}

func (c *SchemaRegistryClient) LookupSchema(ctx context.Context, schemaID int) (string, error) {
	_ = ctx
	if schemaID <= 0 {
		return "", errSchemaIDPositive
	}

	c.mu.RLock()
	if s, ok := c.schemaByID[schemaID]; ok {
		c.mu.RUnlock()
		return s, nil
	}
	c.mu.RUnlock()

	schema, err := c.client.GetSchema(schemaID)
	if err != nil {
		return "", fmt.Errorf("lookup schema in schema-registry: %w", err)
	}
	if schema == nil || strings.TrimSpace(schema.Schema()) == "" {
		return "", errEmptySchema
	}

	value := schema.Schema()
	c.mu.Lock()
	c.schemaByID[schemaID] = value
	c.mu.Unlock()
	return value, nil
}

package avro

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/linkedin/goavro/v2"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

var (
	errSchemaRegistryNil    = errors.New("schema registry client is nil")
	errUpdatesSubjectEmpty  = errors.New("updates subject is empty")
	errFailuresSubjectEmpty = errors.New("failures subject is empty")
	errNotRecord            = errors.New("decoded link update is not a record")
	errNotFailuresRecord    = errors.New("decoded failures report is not a record")
	errUnionBranchString    = errors.New("union branch string is missing")
	errInvalidSchemaID      = errors.New("invalid schema id")
	errPayloadTooShort      = errors.New("avro payload is too short")
)

const (
	magicByte = byte(0)

	linkUpdateEventSchema = `{
  "type": "record",
  "name": "LinkUpdateEvent",
  "namespace": "com.example.notification",
  "fields": [
    {"name": "id", "type": "long", "doc": "ID ссылки"},
    {"name": "url", "type": "string", "doc": "Ссылка"},
    {"name": "description", "type": ["null", "string"], "default": null, "doc": "Описание изменений"},
    {"name": "tgChatIDs", "type": {"type": "array", "items": "long"}, "doc": "ИД чатов"}
  ]
}`

	checkFailuresReportSchema = `{
  "type": "record",
  "name": "CheckFailuresReport",
  "namespace": "com.example.notification",
  "fields": [
    {"name": "tgChatID", "type": "long", "doc": "ИД чата"},
    {"name": "failures", "type": {"type": "array", "items": {
      "type": "record",
      "name": "LinkCheckFailure",
      "fields": [
        {"name": "url", "type": "string"},
        {"name": "reason", "type": "string"}
      ]
    }}, "doc": "Ошибки проверки ссылок"}
  ]
}`
)

type EventCodec struct {
	registry *SchemaRegistryClient

	updateSchemaID   int
	failuresSchemaID int
	updateCodec      *goavro.Codec
	failuresCodec    *goavro.Codec

	mu        sync.RWMutex
	codecByID map[int]*goavro.Codec
}

func NewEventCodec(ctx context.Context, registry *SchemaRegistryClient, updatesSubject, failuresSubject string) (*EventCodec, error) {
	if registry == nil {
		return nil, errSchemaRegistryNil
	}
	updatesSubject = strings.TrimSpace(updatesSubject)
	failuresSubject = strings.TrimSpace(failuresSubject)
	if updatesSubject == "" {
		return nil, errUpdatesSubjectEmpty
	}
	if failuresSubject == "" {
		return nil, errFailuresSubjectEmpty
	}

	updateID, err := registry.RegisterSchema(ctx, updatesSubject, linkUpdateEventSchema)
	if err != nil {
		return nil, fmt.Errorf("register updates schema: %w", err)
	}
	failuresID, err := registry.RegisterSchema(ctx, failuresSubject, checkFailuresReportSchema)
	if err != nil {
		return nil, fmt.Errorf("register failures schema: %w", err)
	}

	updateCodec, err := goavro.NewCodec(linkUpdateEventSchema)
	if err != nil {
		return nil, fmt.Errorf("build updates avro codec: %w", err)
	}
	failuresCodec, err := goavro.NewCodec(checkFailuresReportSchema)
	if err != nil {
		return nil, fmt.Errorf("build failures avro codec: %w", err)
	}

	return &EventCodec{
		registry:         registry,
		updateSchemaID:   updateID,
		failuresSchemaID: failuresID,
		updateCodec:      updateCodec,
		failuresCodec:    failuresCodec,
		codecByID: map[int]*goavro.Codec{
			updateID:   updateCodec,
			failuresID: failuresCodec,
		},
	}, nil
}

func (c *EventCodec) EncodeLinkUpdate(update botapi.LinkUpdate) ([]byte, error) {
	native := map[string]interface{}{
		"id":          update.ID,
		"url":         update.URL,
		"description": unionNullableString(update.Description),
		"tgChatIDs":   toIfaceInt64Slice(update.TgChatIDs),
	}
	body, err := c.updateCodec.BinaryFromNative(nil, native)
	if err != nil {
		return nil, fmt.Errorf("encode link update avro: %w", err)
	}
	return wrapWithConfluentHeader(c.updateSchemaID, body)
}

func (c *EventCodec) DecodeLinkUpdate(ctx context.Context, payload []byte) (botapi.LinkUpdate, error) {
	var out botapi.LinkUpdate
	schemaID, body, err := unwrapConfluentHeader(payload)
	if err != nil {
		return out, err
	}
	codec, err := c.codecForSchema(ctx, schemaID)
	if err != nil {
		return out, err
	}

	native, _, err := codec.NativeFromBinary(body)
	if err != nil {
		return out, fmt.Errorf("decode link update avro: %w", err)
	}
	rec, ok := native.(map[string]interface{})
	if !ok {
		return out, errNotRecord
	}

	if urlVal, okURL := rec["url"].(string); okURL {
		out.URL = urlVal
	}
	id, err := anyToInt64(rec["id"])
	if err != nil {
		return out, fmt.Errorf("decode link update id: %w", err)
	}
	out.ID = id
	desc, err := parseNullableString(rec["description"])
	if err != nil {
		return out, fmt.Errorf("decode link update description: %w", err)
	}
	out.Description = desc
	ids, err := parseInt64Array(rec["tgChatIDs"])
	if err != nil {
		return out, fmt.Errorf("decode link update tgChatIDs: %w", err)
	}
	out.TgChatIDs = ids
	return out, nil
}

func (c *EventCodec) EncodeCheckFailures(report botapi.CheckFailuresReport) ([]byte, error) {
	failures := make([]interface{}, 0, len(report.Failures))
	for _, f := range report.Failures {
		failures = append(failures, map[string]interface{}{
			"url":    f.URL,
			"reason": f.Reason,
		})
	}

	native := map[string]interface{}{
		"tgChatID": report.TgChatID,
		"failures": failures,
	}
	body, err := c.failuresCodec.BinaryFromNative(nil, native)
	if err != nil {
		return nil, fmt.Errorf("encode failures report avro: %w", err)
	}
	return wrapWithConfluentHeader(c.failuresSchemaID, body)
}

func (c *EventCodec) DecodeCheckFailures(ctx context.Context, payload []byte) (botapi.CheckFailuresReport, error) {
	var out botapi.CheckFailuresReport
	schemaID, body, err := unwrapConfluentHeader(payload)
	if err != nil {
		return out, err
	}
	codec, err := c.codecForSchema(ctx, schemaID)
	if err != nil {
		return out, err
	}

	native, _, err := codec.NativeFromBinary(body)
	if err != nil {
		return out, fmt.Errorf("decode failures report avro: %w", err)
	}
	rec, ok := native.(map[string]interface{})
	if !ok {
		return out, errNotFailuresRecord
	}

	chatID, err := anyToInt64(rec["tgChatID"])
	if err != nil {
		return out, fmt.Errorf("decode failures report tgChatID: %w", err)
	}
	out.TgChatID = chatID

	failures, err := parseFailures(rec["failures"])
	if err != nil {
		return out, fmt.Errorf("decode failures report failures: %w", err)
	}
	out.Failures = failures
	return out, nil
}

func (c *EventCodec) codecForSchema(ctx context.Context, schemaID int) (*goavro.Codec, error) {
	c.mu.RLock()
	if codec, ok := c.codecByID[schemaID]; ok {
		c.mu.RUnlock()
		return codec, nil
	}
	c.mu.RUnlock()

	schema, err := c.registry.LookupSchema(ctx, schemaID)
	if err != nil {
		return nil, err
	}
	codec, err := goavro.NewCodec(schema)
	if err != nil {
		return nil, fmt.Errorf("build avro codec for schema id %d: %w", schemaID, err)
	}

	c.mu.Lock()
	c.codecByID[schemaID] = codec
	c.mu.Unlock()
	return codec, nil
}

func unionNullableString(value *string) interface{} {
	if value == nil {
		return goavro.Union("null", nil)
	}
	return goavro.Union("string", *value)
}

func toIfaceInt64Slice(values []int64) []interface{} {
	out := make([]interface{}, 0, len(values))
	for _, v := range values {
		out = append(out, v)
	}
	return out
}

func parseNullableString(value interface{}) (*string, error) {
	var nilStr *string
	if value == nil {
		return nilStr, nil
	}
	union, ok := value.(map[string]interface{})
	if !ok {
		return nilStr, fmt.Errorf("invalid union type: %T", value)
	}
	if _, hasNull := union["null"]; hasNull {
		return nilStr, nil
	}
	raw, okStr := union["string"]
	if !okStr {
		return nilStr, errUnionBranchString
	}
	v, okV := raw.(string)
	if !okV {
		return nilStr, fmt.Errorf("string value has wrong type: %T", raw)
	}
	return &v, nil
}

func parseInt64Array(value interface{}) ([]int64, error) {
	arr, ok := value.([]interface{})
	if !ok {
		return nil, fmt.Errorf("array value has wrong type: %T", value)
	}
	out := make([]int64, 0, len(arr))
	for _, item := range arr {
		v, err := anyToInt64(item)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func parseFailures(value interface{}) ([]botapi.LinkCheckFailure, error) {
	arr, ok := value.([]interface{})
	if !ok {
		return nil, fmt.Errorf("failures has wrong type: %T", value)
	}
	out := make([]botapi.LinkCheckFailure, 0, len(arr))
	for _, item := range arr {
		rec, recOk := item.(map[string]interface{})
		if !recOk {
			return nil, fmt.Errorf("failure item has wrong type: %T", item)
		}
		url, _ := rec["url"].(string)
		reason, _ := rec["reason"].(string)
		out = append(out, botapi.LinkCheckFailure{URL: url, Reason: reason})
	}
	return out, nil
}

func anyToInt64(value interface{}) (int64, error) {
	switch v := value.(type) {
	case int64:
		return v, nil
	case int32:
		return int64(v), nil
	case int:
		return int64(v), nil
	case float64:
		return int64(v), nil
	default:
		return 0, fmt.Errorf("value has wrong numeric type: %T", value)
	}
}

func wrapWithConfluentHeader(schemaID int, payload []byte) ([]byte, error) {
	if schemaID <= 0 {
		return nil, errInvalidSchemaID
	}
	const headerSize = 5
	framed := make([]byte, headerSize+len(payload))
	framed[0] = magicByte
	binary.BigEndian.PutUint32(framed[1:5], uint32(schemaID))
	copy(framed[5:], payload)
	return framed, nil
}

func unwrapConfluentHeader(payload []byte) (int, []byte, error) {
	const minPayloadSize = 5
	if len(payload) < minPayloadSize {
		return 0, nil, errPayloadTooShort
	}
	if payload[0] != magicByte {
		return 0, nil, fmt.Errorf("unsupported magic byte: %d", payload[0])
	}
	schemaID := int(binary.BigEndian.Uint32(payload[1:5]))
	if schemaID <= 0 {
		return 0, nil, errInvalidSchemaID
	}
	return schemaID, payload[5:], nil
}

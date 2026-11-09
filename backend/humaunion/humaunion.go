package humaunion

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path"
	"reflect"
	"slices"
	"strings"

	"github.com/Alia5/steaminputdb.com/humajson"
	"github.com/danielgtaylor/huma/v2"
)

type TypeUnion[T any] struct {
	Value     T
	typeIndex int
}

func (t TypeUnion[T]) Nil() bool {
	v := reflect.ValueOf(t.Value)
	for i := 0; i < v.NumField(); i++ {
		if v.Type().Field(i).IsExported() && !v.Field(i).IsZero() {
			return false
		}
	}
	return true
}

func (t *TypeUnion[T]) Member() (any, T) {
	v := reflect.ValueOf(t.Value)
	if t.typeIndex > 0 {
		return v.Field(t.typeIndex - 1).Interface(), t.Value
	}
	for i := 0; i < v.NumField(); i++ {
		if v.Type().Field(i).IsExported() && !v.Field(i).IsZero() {
			return v.Field(i).Interface(), t.Value
		}
	}
	return nil, t.Value
}

func (t TypeUnion[T]) MarshalJSON() ([]byte, error) {
	v := reflect.ValueOf(t.Value)
	if t.typeIndex > 0 {
		return json.Marshal(v.Field(t.typeIndex - 1).Interface())
	}
	for i := 0; i < v.NumField(); i++ {
		if v.Type().Field(i).IsExported() && !v.Field(i).IsZero() {
			return json.Marshal(v.Field(i).Interface())
		}
	}
	return []byte("null"), nil
}

func (t *TypeUnion[T]) UnmarshalJSON(data []byte) error {
	v := reflect.TypeFor[T]()
	if !bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		for i := 0; i < v.NumField(); i++ {
			if !v.Field(i).IsExported() {
				continue
			}
			var value T
			err := humajson.Unmarshal(
				data,
				reflect.ValueOf(&value).Elem().Field(i).Addr().Interface(),
			)
			if err != nil {
				continue
			}
			t.Value = value
			t.typeIndex = i + 1
			return nil
		}
	}
	return fmt.Errorf("value (%s) does not match any field of %s", data, v)
}

func (t TypeUnion[T]) Type() reflect.Type {
	v := reflect.ValueOf(t.Value)
	for i := 0; i < v.NumField(); i++ {
		if v.Type().Field(i).IsExported() && !v.Field(i).IsZero() {
			armType := v.Type().Field(i).Type
			for armType.Kind() == reflect.Pointer {
				armType = armType.Elem()
			}
			return armType
		}
	}
	return nil
}

func (t TypeUnion[T]) TypeName() string {
	typ := t.Type()
	if typ == nil {
		return ""
	}
	return typ.Name()
}

func (t TypeUnion[T]) propSchemas(r huma.Registry) []*huma.Schema {
	schemas := []*huma.Schema{}
	unionType := reflect.TypeFor[T]()
	schema := r.Schema(unionType, false, "")
	if schema == nil {
		return schemas
	}
	for field := range unionType.Fields() {
		if !field.IsExported() {
			continue
		}
		propSchema := huma.SchemaFromField(r, field, field.Name)
		if propSchema == nil {
			continue
		}
		fieldType := field.Type
		for fieldType.Kind() == reflect.Pointer {
			fieldType = fieldType.Elem()
		}
		if propSchema.Ref != "" {
			refSchema := r.SchemaFromRef(propSchema.Ref)
			if refSchema.Title == "" {
				refSchema.Title = path.Base(propSchema.Ref)
			}
			schemas = append(schemas, &huma.Schema{
				Ref:   propSchema.Ref,
				Title: field.Name,
			})
			continue
		}
		copy := *propSchema
		copy.Nullable = false
		constValue, ok := copy.Const.(string)
		if ok && copy.Type == "string" && constValue != "" {
			copy.Title = fmt.Sprintf("\"%s\"", constValue)
		} else {
			copy.Title = field.Name
			if len(copy.Enum) > 0 {
				values := make([]string, 0, len(copy.Enum))
				for _, enumValue := range copy.Enum {
					values = append(values, fmt.Sprintf("%v", enumValue))
				}
				if copy.Description == "" {
					copy.Description = fmt.Sprintf("Allowed values: `%s`", strings.Join(values, "`, `"))
				}
			}
		}
		schemas = append(schemas, &copy)

	}
	return schemas
}

type FieldsToOneOf[T any] struct {
	TypeUnion[T]
}

func (f FieldsToOneOf[T]) Schema(r huma.Registry) *huma.Schema {
	return &huma.Schema{
		OneOf: f.propSchemas(r),
	}
}

type FieldsToAnyOf[T any] struct {
	TypeUnion[T]
}

func (f FieldsToAnyOf[T]) Schema(r huma.Registry) *huma.Schema {
	return &huma.Schema{
		AnyOf: f.propSchemas(r),
	}
}

type FieldsToAllOf[T any] struct {
	TypeUnion[T]
}

func (f FieldsToAllOf[T]) Schema(r huma.Registry) *huma.Schema {
	return &huma.Schema{
		AllOf: f.propSchemas(r),
	}
}

func hasRequiredFields(v reflect.Value, data []byte) bool { // nolint
	keys := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &keys); err != nil {
		return true
	}
	return requiredFieldsPresent(v, keys)
}

func requiredFieldsPresent(v reflect.Value, keys map[string]json.RawMessage) bool { //nolint
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return true
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return true
	}
	unionType := v.Type()
	for i := 0; i < unionType.NumField(); i++ {
		field := unionType.Field(i)
		if !field.IsExported() {
			continue
		}
		name, opts, _ := strings.Cut(field.Tag.Get("json"), ",")
		if field.Anonymous && name == "" {
			if !requiredFieldsPresent(v.Field(i), keys) {
				return false
			}
			continue
		}
		if name == "" || name == "-" {
			continue
		}
		if strings.Contains(opts, "omitempty") || strings.Contains(opts, "omitzero") {
			continue
		}
		if _, ok := keys[name]; !ok {
			return false
		}
	}
	return true
}

func hasMatchingConstOrEnumTags(v reflect.Value) bool { // nolint
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return true
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return true
	}
	armType := v.Type()
	for i := 0; i < armType.NumField(); i++ {
		field := armType.Field(i)
		if !field.IsExported() {
			continue
		}
		decoded := v.Field(i)
		for decoded.Kind() == reflect.Pointer && !decoded.IsNil() {
			decoded = decoded.Elem()
		}
		if decoded.Kind() == reflect.Struct {
			if !hasMatchingConstOrEnumTags(decoded) {
				return false
			}
			continue
		}
		if decoded.Kind() != reflect.String || decoded.String() == "" {
			continue
		}
		if expected, ok := field.Tag.Lookup("const"); ok && decoded.String() != expected {
			return false
		}
		if allowed, ok := field.Tag.Lookup("enum"); ok && !slices.Contains(strings.Split(allowed, ","), decoded.String()) {
			return false
		}
	}
	return true
}

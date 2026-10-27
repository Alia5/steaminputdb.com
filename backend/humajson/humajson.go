package humajson

import (
	"encoding/json"
	"errors"
	"reflect"
	"sync"

	"github.com/danielgtaylor/huma/v2"
)

type typeSchema struct {
	registry huma.Registry
	schema   *huma.Schema
}

var typeSchemas sync.Map

func Unmarshal(data []byte, v any) error {
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	t := reflect.TypeOf(v)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	schema, ok := typeSchemas.Load(t)
	if !ok {
		r := huma.NewMapRegistry(
			"#/components/schemas/",
			huma.DefaultSchemaNamer,
		)
		schema, _ = typeSchemas.LoadOrStore(t, &typeSchema{
			registry: r,
			schema:   r.Schema(t, true, t.Name()),
		})
	}
	ts := schema.(*typeSchema)
	res := &huma.ValidateResult{}
	huma.Validate(
		ts.registry,
		ts.schema,
		huma.NewPathBuffer([]byte{}, 0),
		huma.ModeReadFromServer,
		raw,
		res,
	)
	if len(res.Errors) > 0 {
		return errors.Join(res.Errors...)
	}
	return json.Unmarshal(data, v)
}

func Marshal(v any) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return data, nil
}

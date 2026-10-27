package types

import (
	"cmp"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

func EnumSchema[T cmp.Ordered](s *huma.Schema, doc string, values map[T]string) *huma.Schema {
	keys := slices.Sorted(maps.Keys(values))
	parts := make([]string, len(keys))
	s.Enum = make([]any, len(keys))
	for i, k := range keys {
		if s.Type == huma.TypeString {
			s.Enum[i] = fmt.Sprintf("%v", k)
		} else {
			s.Enum[i] = reflect.ValueOf(k).Convert(reflect.TypeFor[float64]()).Interface()
		}
		parts[i] = fmt.Sprintf("%v=%s", k, values[k])
	}
	s.Description = doc + ": " + strings.Join(parts, ", ")
	return s
}

package types

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

func EnumSchema[T cmp.Ordered](s *huma.Schema, doc string, values map[T]string) *huma.Schema {
	keys := slices.Sorted(maps.Keys(values))
	parts := make([]string, len(keys))
	s.Enum = make([]any, len(keys))
	for i, k := range keys {
		s.Enum[i] = k
		parts[i] = fmt.Sprintf("%v=%s", k, values[k])
	}
	s.Description = doc + ": " + strings.Join(parts, ", ")
	return s
}

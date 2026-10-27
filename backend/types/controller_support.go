package types

import "github.com/danielgtaylor/huma/v2"

type ControllerSupportLevel int

const (
	ControllerSupportLevelNone    ControllerSupportLevel = 0
	ControllerSupportLevelPartial ControllerSupportLevel = 1
	ControllerSupportLevelFull    ControllerSupportLevel = 2
)

func (ControllerSupportLevel) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return EnumSchema(
		s, "Steam controller support level",
		map[ControllerSupportLevel]string{
			ControllerSupportLevelNone:    "None",
			ControllerSupportLevelPartial: "Partial",
			ControllerSupportLevelFull:    "Full",
		},
	)
}

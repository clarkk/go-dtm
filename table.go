package dtm

import (
	"maps"
	"slices"
)

type (
	schema struct {
		schema_base
		public 		bool
		env_access 	[]string
	}
	
	schema_base struct {
		resource			string
		
		enums				Enums
		enums_extension		map[string]Enums
		
		features			Feature_rules
		features_extension	map[string]Feature_rules
	}
)

func (m schema_base) Resource() string {
	return m.resource
}

func (m schema_base) Enum(field string) Enum {
	enum, ok := m.enums[field]
	if !ok {
		panic("dtm: enum field not found in "+m.resource+": "+field)
	}
	return enum
}

func (m schema_base) Enum_values(field string) []string {
	return m.enums.Enum_values(field)
}

func (m schema_base) Enums() Enums {
	return maps.Clone(m.enums)
}

func (m schema_base) Feature_enabled(features []string) bool {
	return m.features.Enabled(features)
}

func (m schema_base) Feature_field_enabled(field string, features []string) bool {
	return m.features.Field_enabled(field, features)
}

func (b schema_base) with_extension(extension string) schema_base {
	if enums, exists := b.enums_extension[extension]; exists {
		b.enums = b.enums.Merge(enums)
	}
	if features, exists := b.features_extension[extension]; exists {
		b.features = b.features.Merge(features)
	}
	return b
}

func (m schema) Base() schema_base {
	return m.schema_base
}

func (m schema) Public() bool {
	return m.public
}

func (m schema) Env_access() []string {
	return slices.Clone(m.env_access)
}
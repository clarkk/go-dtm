package dtm

type Build_schema struct {
	Resource		string
	Enums			Enums
	Enums_extension	map[string]Enums
	Public			bool
	Env_access		[]string
}

func (b Build_schema) Build() schema {
	return schema{
		schema_base: schema_base{
			resource:			b.Resource,
			enums:				b.Enums,
			enums_extension:	b.Enums_extension,
		},
		public:			b.Public,
		env_access:		b.Env_access,
	}
}
package dtm

type Build_schema struct {
	Resource			string
	Public				bool
	Env_access			[]string
	
	Enums				Enums
	Enums_extension		map[string]Enums
	
	Features			Feature_rules
	Features_extension	map[string]Feature_rules
}

func (b Build_schema) Build() schema {
	return schema{
		schema_base: schema_base{
			resource:			b.Resource,
			enums:				b.Enums,
			enums_extension:	b.Enums_extension,
			features:			b.Features,
			features_extension: b.Features_extension,
		},
		public:			b.Public,
		env_access:		b.Env_access,
	}
}
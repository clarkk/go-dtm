package dtm

import (
	"fmt"
	"maps"
	"slices"
	"encoding/json/v2"
	"database/sql/driver"
)

type (
	Feature		string
	
	Features	[]Feature
	
	Feature_rules struct {
		Required	Feature
		Fields		map[string]Feature
    }
)

func (f Features) Enabled(v Feature) bool {
	return slices.Contains(f, v)
}

func (f Features) Value() (driver.Value, error){
	if f == nil {
		return "[]", nil
	}
	data, err := json.Marshal(f)
	if err != nil {
		return nil, err
	}
	return string(data), nil
}

func (f Features) Strings() []string {
	values := make([]string, len(f))
	for i, v := range f {
		values[i] = string(v)
	}
	return values
}

func (f *Features) Scan(src any) error {
	var data []byte
	switch v := src.(type) {
	case []byte:
	    data = v
	case string:
	    data = []byte(v)
	default:
	    return fmt.Errorf("Invalid features type: %T", src)
	}
	return json.Unmarshal(data, f)
}

func (r Feature_rules) Enabled(features []string) bool {
	return r.Required == "" || slices.Contains(features, string(r.Required))
}

func (r Feature_rules) Field_enabled(field string, features []string) bool {
	f, exists := r.Fields[field]
	return !exists || slices.Contains(features, string(f))
}

func (r Feature_rules) Merge(extension Feature_rules) Feature_rules {
	fields := make(map[string]Feature, len(r.Fields) + len(extension.Fields))
	maps.Copy(fields, r.Fields)
	maps.Copy(fields, extension.Fields)
	if extension.Required != "" {
		r.Required = extension.Required
	}
	r.Fields = fields
	return r
}
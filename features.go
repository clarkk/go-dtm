package dtm

import (
	"fmt"
	"slices"
	"encoding/json/v2"
	"database/sql/driver"
)

type (
	Feature		string
	Features	[]Feature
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

func (f *Features) Scan(src any) error {
	var data []byte
	switch v := src.(type) {
	case []byte:
	    data = v
	case string:
	    data = []byte(v)
	default:
	    return fmt.Errorf("invalid features type: %T", src)
	}
	return json.Unmarshal(data, f)
}
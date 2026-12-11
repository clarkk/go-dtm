package dtm

import "net/http"

type (
	Constraints struct{
		constraints	[]constraint
	}
	
	env_lang_error interface {
		Env_lang_error(key string, replace map[string]any) error
	}
	
	constraint struct {
		fn			exists_func
		id			uint64
		error_key	string
	}
	
	exists_func		func(id uint64) (exists bool, err error)
)

func NewConstraints() *Constraints {
	return &Constraints{}
}

func (c *Constraints) Add(fn exists_func, id uint64, error_key string) *Constraints {
	c.constraints = append(c.constraints, constraint{fn, id, error_key})
	return c
}

func (c *Constraints) Exec(m env_lang_error) error {
	for _, constraint := range c.constraints {
		exists, err := constraint.fn(constraint.id)
		if err != nil {
			return err
		}
		if exists {
			return NewError(http.StatusBadRequest, m.Env_lang_error(constraint.error_key, nil))
		}
	}
	return nil
}
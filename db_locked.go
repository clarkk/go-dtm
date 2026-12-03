package dtm

import (
	"errors"
	"github.com/clarkk/go-dbd/sqlc"
)

type (
	Locked_update struct {
		update locked_entry
	}
	
	Locked_delete struct {
		delete locked_entry
	}
	
	locked_entry struct {
		db			DB_query
		id			uint64
		resource	string
	}
)

func (s Locked_update) Update(fields sqlc.Map, where *sqlc.Where_clause) error {
	e := s.update
	if e.resource == "" {
		return errors.New("Invalid locked update entry")
	}
	
	return e.db.tx.Update(
		sqlc.Update_id(e.resource, e.id).
		Fields(fields).
		Where(where))
}

func (s Locked_delete) Delete(where *sqlc.Where_clause) (empty bool, err error){
	e := s.delete
	if e.resource == "" {
		return false, errors.New("Invalid locked delete entry")
	}
	
	return e.db.tx.Delete(
		sqlc.Delete_id(e.resource, e.id).
		Where(where))
}

func (s DB_query) Lock_update(id uint64, fields []string, where *sqlc.Where_clause, scan []any) (locked Locked_update, empty bool, err error){
    locked.update, empty, err = s.query_row_lock_for_update(id, fields, where, scan)
    return
}

func (s DB_query) Lock_delete(id uint64, fields []string, where *sqlc.Where_clause, scan []any) (locked Locked_delete, empty bool, err error){
    locked.delete, empty, err = s.query_row_lock_for_update(id, fields, where, scan)
    return
}

func (s DB_query) query_row_lock_for_update(id uint64, fields []string, where *sqlc.Where_clause, scan []any) (locked locked_entry, empty bool, err error){
	q := s.Select_query_id(id, fields, nil).
		Where(where).
		Lock_for_update()
	empty, err = s.Query_row(q, scan)
	if err != nil {
		return
	}
	locked = locked_entry{
		db:			s,
		id:			id,
		resource:	s.Resource(),
	}
	return
}
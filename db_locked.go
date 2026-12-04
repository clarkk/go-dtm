package dtm

import (
	"errors"
	"github.com/clarkk/go-dbd/sqlc"
)

type (
	Locked_update struct {
		update		locked_entry
	}
	
	Locked_delete struct {
		delete		locked_entry
	}
	
	locked_entry struct {
		db			DB_query
		id			uint64
		resource	string
	}
)

func (s DB_query) Lock_update(id uint64, fields []string, where *sqlc.Where_clause, scan []any) (*Locked_update, error){
	entry, empty, err := s.query_row_locked(id, fields, where, scan)
	if empty {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &Locked_update{update: entry}, nil
}

func (s DB_query) Lock_delete(id uint64, fields []string, where *sqlc.Where_clause, scan []any) (*Locked_delete, error){
	entry, empty, err := s.query_row_locked(id, fields, where, scan)
	if empty {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &Locked_delete{delete: entry}, nil
}

func (s *Locked_update) Update(fields sqlc.Map, where *sqlc.Where_clause) error {
	if s == nil || s.update.resource == "" {
		return errors.New("Invalid locked update entry")
	}
	
	entry := &s.update
	return entry.db.tx.Update(
		sqlc.Update_id(entry.resource, entry.id).
		Fields(fields).
		Where(where))
}

func (s *Locked_delete) Delete(where *sqlc.Where_clause) (empty bool, err error){
	if s == nil || s.delete.resource == "" {
		return false, errors.New("Invalid locked delete entry")
	}
	
	entry := &s.delete
	return entry.db.tx.Delete(
		sqlc.Delete_id(entry.resource, entry.id).
		Where(where))
}

func (s DB_query) query_row_locked(id uint64, fields []string, where *sqlc.Where_clause, scan []any) (locked locked_entry, empty bool, err error){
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
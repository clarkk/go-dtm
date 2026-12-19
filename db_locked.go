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
		where		*sqlc.Where_clause
	}
)

func (s DB_query) Lock_update(id uint64, fields []string, joins Joins, where *sqlc.Where_clause, scan []any) (*Locked_update, error){
	entry, empty, err := s.query_row_locked(id, fields, joins, where, scan)
	if empty {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &Locked_update{update: entry}, nil
}

func (s DB_query) Lock_delete(id uint64, fields []string, joins Joins, where *sqlc.Where_clause, scan []any) (*Locked_delete, error){
	entry, empty, err := s.query_row_locked(id, fields, joins, where, scan)
	if empty {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &Locked_delete{delete: entry}, nil
}

func (l *Locked_update) Id() uint64 {
	return l.update.id
}

func (l *Locked_update) Update(fields sqlc.Map) (uint64, error){
	if l == nil || l.update.resource == "" {
		return 0, errors.New("Invalid locked update entry")
	}
	entry := &l.update
	return l.update.id, entry.db.tx.Update(
		sqlc.Update_id(entry.resource, entry.id).
		Fields(fields).
		Where(entry.where))
}

func (l *Locked_delete) Delete() (empty bool, err error){
	if l == nil || l.delete.resource == "" {
		return false, errors.New("Invalid locked delete entry")
	}
	entry := &l.delete
	return entry.db.tx.Delete(
		sqlc.Delete_id(entry.resource, entry.id).
		Where(entry.where))
}

func (s DB_query) query_row_locked(id uint64, fields []string, joins Joins, where *sqlc.Where_clause, scan []any) (locked locked_entry, empty bool, err error){
	if len(fields) == 0 {
		var ignore uint64
		fields	= []string{"id"}
		scan	= []any{&ignore}
	}
	
	q := s.Select_query_id(id, fields, joins).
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
		where:		where,
	}
	return
}
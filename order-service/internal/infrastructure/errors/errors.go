package errors

import "errors"

var (
	ErrDBInsertionFailed = errors.New("failed to insert new row to db")
	ErrKVInsertionFailed = errors.New("failed to insert pair to kv storage")
)

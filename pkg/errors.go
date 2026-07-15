package pkg

import "errors"

var (
	ErrProductNotFound = errors.New("product not found")
	ErrCacheMiss       = errors.New("cannot found cache")
)

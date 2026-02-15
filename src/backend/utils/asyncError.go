package utils

import (
	"errors"
	"strings"
	"sync"
)

// AsyncError - асинхронный сборщик ошибок
type AsyncError struct {
	mu   sync.Mutex
	errs []error
}

// Err - чек ошибки
func (ae *AsyncError) Err() error {
	if len(ae.errs) > 0 {
		var errStr = make([]string, len(ae.errs))
		for i := range ae.errs {
			errStr[i] = ae.errs[i].Error()
		}
		return errors.New(strings.Join(errStr, "\n"))
	}
	return nil
}

// AddErrorIfExists - ...
func (ae *AsyncError) AddErrorIfExists(err error) {
	if err != nil {
		ae.mu.Lock()
		ae.errs = append(ae.errs, err)
		ae.mu.Unlock()
	}
}

// NewAsyncError - ...
func NewAsyncError() AsyncError { return AsyncError{errs: make([]error, 0)} }

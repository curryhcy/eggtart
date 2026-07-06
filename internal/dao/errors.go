package dao

import "errors"

var ErrConcurrentStateChanged = errors.New("concurrent state changed")

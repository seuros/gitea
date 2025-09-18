// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package healthcheck

import (
	"sync/atomic"
)

var (
	// isInitializing indicates if the application is still initializing
	isInitializing atomic.Bool
	// isMigrating indicates if database migrations are running
	isMigrating atomic.Bool
)

// SetInitializing sets the initialization state
func SetInitializing(v bool) {
	isInitializing.Store(v)
}

// IsInitializing returns whether the application is initializing
func IsInitializing() bool {
	return isInitializing.Load()
}

// SetMigrating sets the migration state
func SetMigrating(v bool) {
	isMigrating.Store(v)
}

// IsMigrating returns whether database migrations are running
func IsMigrating() bool {
	return isMigrating.Load()
}
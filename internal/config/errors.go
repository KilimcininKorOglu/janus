// Package config provides configuration structures for Janus ping tool.
package config

import "errors"

// Configuration validation errors.
var (
	ErrNoTargets               = errors.New("no target addresses specified")
	ErrInvalidInterval         = errors.New("interval must be positive")
	ErrInvalidTimeout          = errors.New("timeout must be positive")
	ErrInvalidPayloadSize      = errors.New("payload size must be between 0 and 65507 bytes")
	ErrInvalidTTL              = errors.New("TTL must be between 1 and 255")
	ErrInvalidPort             = errors.New("port must be between 0 and 65535")
	ErrConflictingPrivilegeFlags = errors.New("cannot use both --privileged and --unprivileged")
)

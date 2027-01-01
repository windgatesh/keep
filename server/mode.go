package server

import (
	"fmt"
	"time"
)

const (
	Personal Mode = "personal"
	Business Mode = "business"
)

type Mode string

type policy struct {
	accounts  bool
	session   time.Duration
	unchecked time.Duration
	check     time.Duration
}

var policies = map[Mode]policy{
	Personal: {accounts: true, session: 90 * 24 * time.Hour, unchecked: 30 * 24 * time.Hour, check: 30 * time.Minute},
	Business: {accounts: false, session: 30 * 24 * time.Hour, unchecked: 12 * time.Hour, check: 5 * time.Minute},
}

func modeFrom(raw string) (Mode, error) {
	mode := Mode(raw)

	if _, known := policies[mode]; !known {
		return "", fmt.Errorf("config: set %s to %s, for you and your family, or %s, for a company", envMode, Personal, Business)
	}

	return mode, nil
}

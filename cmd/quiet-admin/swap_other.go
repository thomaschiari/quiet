//go:build !darwin

package main

import "errors"

func exchangeDirectories(_, _ string) error {
	return errors.New("atomic release exchange requires macOS")
}

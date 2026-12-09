//go:build !darwin

package preview

import "errors"

func bootSample() (string, int64, error) { return "", 0, errors.New("system clock requires macOS") }

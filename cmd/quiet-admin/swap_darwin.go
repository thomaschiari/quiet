package main

import "golang.org/x/sys/unix"

func exchangeDirectories(live, staged string) error {
	// No sequential renames and no fallback: either both directories exchange
	// names atomically on the system volume, or the operation fails unchanged.
	return unix.RenamexNp(live, staged, unix.RENAME_SWAP)
}

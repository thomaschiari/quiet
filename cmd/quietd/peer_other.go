//go:build !darwin

package main

import "net"

func authorized(*net.UnixConn, int) bool { return false }

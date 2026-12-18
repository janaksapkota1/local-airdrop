//go:build !unix && !windows

package transfer

func freeBytes(string) int64 { return -1 }

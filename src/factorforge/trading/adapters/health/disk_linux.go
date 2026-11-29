// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
//go:build linux

package health

import "syscall"

func freeBytes(path string) (uint64, error) {
	var stat syscall.Statfs_t
	err := syscall.Statfs(path, &stat)
	return stat.Bavail * uint64(stat.Bsize), err
}

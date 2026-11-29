// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build !linux

package health

import "errors"

func freeBytes(path string) (uint64, error) { return 0, errors.New("LINUX_ISOLATION_REQUIRED") }

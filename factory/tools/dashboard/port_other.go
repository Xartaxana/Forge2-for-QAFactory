//go:build !windows

package dashboard

import "syscall"

// addrInUse is the error a listen on a taken port wraps here.
var addrInUse error = syscall.EADDRINUSE

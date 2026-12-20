//go:build !windows

// card: L-430PKP (the serve taken-port refusal on every OS, CI run 50656483581 go-windows)

package dashboard

import "syscall"

// addrInUse is the error a listen on a taken port wraps here.
var addrInUse error = syscall.EADDRINUSE

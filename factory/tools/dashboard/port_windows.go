//go:build windows

// card: L-430PKP (the serve taken-port refusal on every OS, CI run 50656483581 go-windows)

package dashboard

import "syscall"

// addrInUse is the error a listen on a taken port wraps here: Winsock's WSAEADDRINUSE (10048), which syscall.EADDRINUSE
// does not match on Windows (CI run 50656483581, job go-windows).
var addrInUse error = syscall.Errno(10048)

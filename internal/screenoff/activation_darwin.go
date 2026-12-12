package screenoff

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
)

func socketName(i int) string { return fmt.Sprintf("ScreenOff-%d", i) }
func socketSpec(c Config) M {
	sockets := M{}
	for i, ep := range c.Endpoints {
		sockets[socketName(i)] = M{"SockFamily": "IPv4", "SockType": "stream", "SockProtocol": "TCP", "SockNodeName": ep.IP, "SockServiceName": fmt.Sprint(c.Port)}
	}
	return sockets
}
func activateListeners(c Config) (listeners []inheritedListener, err error) {
	lib, e := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	if e != nil {
		return nil, e
	}
	defer purego.Dlclose(lib)
	addr, e := purego.Dlsym(lib, "launch_activate_socket")
	if e != nil {
		return nil, e
	}
	freeAddr, e := purego.Dlsym(lib, "free")
	if e != nil {
		return nil, e
	}
	var activate func(string, *unsafe.Pointer, *uintptr) int32
	var free func(unsafe.Pointer)
	purego.RegisterFunc(&activate, addr)
	purego.RegisterFunc(&free, freeAddr)
	defer func() {
		if err != nil {
			for _, l := range listeners {
				_ = l.listener.Close()
			}
			listeners = nil
		}
	}()
	for i, ep := range c.Endpoints {
		var ptr unsafe.Pointer
		var count uintptr
		rc := activate(socketName(i), &ptr, &count)
		if rc != 0 {
			return listeners, fmt.Errorf("launch_activate_socket(%s): %w", socketName(i), syscall.Errno(rc))
		}
		if ptr == nil || count == 0 || count > 16 {
			if ptr != nil {
				free(ptr)
			}
			return listeners, fmt.Errorf("unexpected launchd socket count %d", count)
		}
		fds := append([]int32(nil), unsafe.Slice((*int32)(ptr), int(count))...)
		free(ptr)
		for _, fd := range fds {
			f := os.NewFile(uintptr(fd), socketName(i))
			if f == nil {
				return listeners, fmt.Errorf("invalid launchd file descriptor")
			}
			listener, e := net.FileListener(f)
			_ = f.Close()
			if e != nil {
				return listeners, e
			}
			actual, ok := listener.Addr().(*net.TCPAddr)
			if !ok || actual.IP.String() != ep.IP || actual.Port != c.Port {
				_ = listener.Close()
				return listeners, fmt.Errorf("unexpected inherited listener address")
			}
			listeners = append(listeners, inheritedListener{ep, listener})
		}
	}
	return listeners, nil
}
func serveActivated(dir string, c Config) error {
	if f, e := os.OpenFile(filepath.Join(dir, "runtime.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600); e == nil {
		defer f.Close()
		log.SetOutput(f)
	}
	listeners, e := activateListeners(c)
	if e != nil {
		return e
	}
	defer func() {
		for _, l := range listeners {
			_ = l.listener.Close()
		}
	}()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	a := &agent{dir: dir, config: c, sleep: sleepDisplay}
	log.Printf("Socket activation: %d listener(s); idle exit after %s", len(listeners), activationIdle)
	e = serveInherited(ctx, a, listeners, activationIdle)
	log.Print("Socket activation: worker exit")
	return e
}

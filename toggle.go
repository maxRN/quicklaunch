package main

import (
	"errors"
	"log"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/progrium/darwinkit/dispatch"
)

func toggleSocket(background bool) net.Listener {
	cache, err := os.UserCacheDir()
	if err != nil {
		log.Fatal(err)
	}
	path := filepath.Join(cache, "quicklaunch.sock")
	conn, err := net.Dial("unix", path)
	if err == nil {
		defer conn.Close()
		if !background {
			if _, err := conn.Write([]byte{1}); err != nil {
				log.Fatal(err)
			}
		}
		return nil
	}
	if errors.Is(err, syscall.ECONNREFUSED) {
		info, err := os.Lstat(path)
		if err != nil || info.Mode()&os.ModeSocket == 0 {
			log.Fatalf("Expected a socket at %s", path)
		}
		if err := os.Remove(path); err != nil {
			log.Fatal(err)
		}
	}
	listener, err := net.Listen("unix", path)
	if err != nil {
		log.Fatal(err)
	}
	return listener
}

func listen(listener net.Listener, toggle func()) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}
		conn.SetReadDeadline(time.Now().Add(time.Second))
		var command [1]byte
		_, err = conn.Read(command[:])
		conn.Close()
		if err == nil && command[0] == 1 {
			dispatch.MainQueue().DispatchAsync(toggle)
		}
	}
}

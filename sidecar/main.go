package main

import (
	"context"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"go.mau.fi/whatsmeow/store/sqlstore"
	_ "modernc.org/sqlite"
)

// version is set by release builds with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	port := flag.Int("port", 8765, "TCP port on 127.0.0.1")
	directory := flag.String("state-dir", ".local/whatsmeow", "Private directory for the device store")
	printVersion := flag.Bool("version", false, "Print the bridge version and exit")
	emitFullSync := flag.Bool("emit-app-state-on-full-sync", false,
		"Emit app state events, such as pinned, archived and muted chats, from the full sync after pairing")
	flag.Parse()
	if *printVersion {
		fmt.Println("whatsmeow-bridge", version)
		return
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, *port, *directory, *emitFullSync); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, port int, directory string, emitFullSync bool) error {
	token := os.Getenv("WHATSMEOW_BRIDGE_TOKEN")
	if _, err := hex.DecodeString(token); err != nil || len(token) != 64 {
		return errors.New("set WHATSMEOW_BRIDGE_TOKEN to a 32-byte token encoded as hexadecimal")
	}

	listener, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return fmt.Errorf("could not bind the loopback endpoint: %w", err)
	}
	defer listener.Close()

	database, err := openStore(ctx, directory)
	if err != nil {
		return errors.New("could not open the Whatsmeow device store")
	}
	defer database.Close()
	bridge := &bridge{lifetime: ctx, database: database, emitFullSyncAppState: emitFullSync}
	if err := bridge.loadDevice(); err != nil {
		return errors.New("could not load the Whatsmeow device")
	}

	server := &http.Server{
		Handler:           bridge.routes(token),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		IdleTimeout:       30 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	stopped := make(chan error, 1)
	go func() { stopped <- server.Serve(listener) }()
	log.Printf("Whatsmeow bridge listening on http://%s", listener.Addr())
	select {
	case err = <-stopped:
	case <-ctx.Done():
		grace, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err = server.Shutdown(grace); err != nil {
			_ = server.Close()
		}
	}
	bridge.mu.Lock()
	defer bridge.mu.Unlock()
	if bridge.client != nil {
		bridge.disconnectDevice()
	}
	return err
}

func openStore(ctx context.Context, directory string) (*sqlstore.Container, error) {
	if err := os.MkdirAll(directory, 0700); err != nil {
		return nil, err
	}
	path, err := filepath.Abs(filepath.Join(directory, "device.db"))
	if err != nil {
		return nil, err
	}
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	dsn := url.URL{
		Scheme:   "file",
		Path:     path,
		RawQuery: "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)",
	}
	return sqlstore.New(ctx, "sqlite", dsn.String(), nil)
}

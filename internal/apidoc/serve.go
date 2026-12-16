package apidoc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"syscall"
	"time"
)

/// Agent:::Serve serve an already generated documentation tree
func Serve(ctx context.Context, address, directory string, stdout io.Writer) error {
	listener, err := listenForDocs(address)
	if err != nil {
		return fmt.Errorf("serve API docs on %s: %w", address, err)
	}
	return serveListener(ctx, listener, directory, stdout)
}

/// Agent:::listenForDocs bind docs address and increment occupied ports
func listenForDocs(address string) (net.Listener, error) {
	listener, err := net.Listen("tcp", address)
	if err == nil {
		return listener, nil
	}
	if !errors.Is(err, syscall.EADDRINUSE) {
		return nil, err
	}
	host, portText, splitErr := net.SplitHostPort(address)
	if splitErr != nil {
		return nil, err
	}
	port, convertErr := strconv.Atoi(portText)
	if convertErr != nil || port <= 0 || port >= 65535 {
		return nil, err
	}
	lastErr := err
	for candidate := port + 1; candidate <= 65535; candidate++ {
		next, listenErr := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(candidate)))
		if listenErr == nil {
			return next, nil
		}
		if !errors.Is(listenErr, syscall.EADDRINUSE) {
			return nil, listenErr
		}
		lastErr = listenErr
	}
	return nil, lastErr
}

/// Agent:::serveListener serve docs on a prepared listener until cancellation
func serveListener(ctx context.Context, listener net.Listener, directory string, stdout io.Writer) error {
	server := &http.Server{
		Handler:           http.FileServer(http.Dir(directory)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	errorsCh := make(chan error, 1)
	go func() {
		errorsCh <- server.Serve(listener)
	}()
	url := "http://" + displayAddress(listener.Addr()) + "/"
	fmt.Fprintln(stdout, servingLine(url, isTerminal(stdout)))
	select {
	case err := <-errorsCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownContext); err != nil {
			_ = server.Close()
		}
		err := <-errorsCh
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

/// Agent:::servingLine format the clickable link shown when serving docs
func servingLine(url string, clickable bool) string {
	if !clickable {
		return "serving API docs at " + url
	}
	return "serving API docs at \x1b]8;;" + url + "\x1b\\" + url + "\x1b]8;;\x1b\\"
}

/// Agent:::isTerminal report whether output goes to an interactive terminal
func isTerminal(writer io.Writer) bool {
	file, ok := writer.(*os.File)
	if !ok || os.Getenv("TERM") == "dumb" {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

/// Agent:::displayAddress make a listener address usable in a browser URL
func displayAddress(address net.Addr) string {
	host, port, err := net.SplitHostPort(address.String())
	if err != nil {
		return address.String()
	}
	if host == "" || host == "::" || host == "0.0.0.0" {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, port)
}

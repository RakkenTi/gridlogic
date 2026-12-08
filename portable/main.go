package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"
	"time"
)

const defaultPort = 48173

var version = "dev"

type listenOutcome struct {
	listener       net.Listener
	alreadyRunning bool
	existingURL    string
	fallbackPort   bool
}

func displayHost(host string) string {
	switch host {
	case "", "0.0.0.0", "::":
		return "127.0.0.1"
	default:
		return host
	}
}

func listenWithFallback(host string, port int, portExplicit bool) (listenOutcome, error) {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	ln, err := net.Listen("tcp", addr)
	if err == nil {
		return listenOutcome{listener: ln}, nil
	}

	if port > 0 && (!portExplicit || port == defaultPort) {
		probeURL := "http://" + net.JoinHostPort(displayHost(host), strconv.Itoa(port))
		if checkExistingInstance(probeURL) {
			return listenOutcome{
				alreadyRunning: true,
				existingURL:    probeURL,
			}, nil
		}
	}

	if !portExplicit {
		fallbackLn, fallbackErr := net.Listen("tcp", net.JoinHostPort(host, "0"))
		if fallbackErr == nil {
			return listenOutcome{
				listener:     fallbackLn,
				fallbackPort: true,
			}, nil
		}
		return listenOutcome{}, fmt.Errorf("bind %s (%v) and ephemeral fallback (%w)", addr, err, fallbackErr)
	}

	return listenOutcome{}, err
}

func launchURL(url string, appMode bool) {
	if appMode {
		usedApp, err := openAppWindow(url)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Could not launch browser automatically: %v\n", err)
			return
		}
		if !usedApp {
			fmt.Println("Chromium/Edge/Brave not found for --app mode; opened in default browser.")
		}
		return
	}
	if err := openBrowser(url); err != nil {
		fmt.Fprintf(os.Stderr, "Could not launch browser automatically: %v\n", err)
	}
}

func main() {
	host := flag.String("host", "127.0.0.1", "Host interface to bind")
	port := flag.Int("port", defaultPort, "TCP port to listen on (0 chooses a random open port)")
	noOpen := flag.Bool("no-open", false, "Do not automatically open a browser window")
	appMode := flag.Bool("app", false, "Open in a standalone chromeless browser app window when available")
	distPath := flag.String("dist", "", "Optional path to an external dist/index.html (overrides embedded bundle)")
	showVersion := flag.Bool("version", false, "Print version information and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("gridlogic %s (%s/%s)\n", version, runtime.GOOS, runtime.GOARCH)
		return
	}

	portExplicit := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "port" {
			portExplicit = true
		}
	})

	indexHTML, err := loadIndexHTML(*distPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	outcome, err := listenWithFallback(*host, *port, portExplicit)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error starting GridLogic server: %v\n", err)
		os.Exit(1)
	}

	if outcome.alreadyRunning {
		fmt.Printf("GridLogic is already running at %s\n", outcome.existingURL)
		if !*noOpen {
			launchURL(outcome.existingURL, *appMode)
		}
		return
	}

	defer outcome.listener.Close()

	actualPort := outcome.listener.Addr().(*net.TCPAddr).Port
	url := "http://" + net.JoinHostPort(displayHost(*host), strconv.Itoa(actualPort))

	if outcome.fallbackPort {
		fmt.Printf("Port %d is in use by another application; switched to %s\n", *port, url)
	}

	srv := &http.Server{
		Handler:           newHandler(indexHTML, version),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		if serveErr := srv.Serve(outcome.listener); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
			return
		}
		errCh <- nil
	}()

	fmt.Printf("GridLogic %s running at %s\n", version, url)
	fmt.Println("Press Ctrl+C to stop.")

	if !*noOpen {
		launchURL(url, *appMode)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		fmt.Printf("\nReceived %s, shutting down...\n", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if shutErr := srv.Shutdown(ctx); shutErr != nil {
			fmt.Fprintf(os.Stderr, "Shutdown error: %v\n", shutErr)
		}
		<-errCh
	case serveErr := <-errCh:
		if serveErr != nil {
			fmt.Fprintf(os.Stderr, "Server error: %v\n", serveErr)
			os.Exit(1)
		}
	}
}

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/tranchida/siroqstudio/internal/model"
	"github.com/tranchida/siroqstudio/internal/server"
	"github.com/tranchida/siroqstudio/internal/siroq"
	"github.com/tranchida/siroqstudio/internal/workspace"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "export":
			runExport(os.Args[2:])
			return
		case "validate":
			runValidate(os.Args[2:])
			return
		case "test":
			runTest(os.Args[2:])
			return
		case "serve":
			runServe(os.Args[2:])
			return
		}
	}
	runServe(os.Args[1:])
}

func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:8090", "HTTP listen address")
	dir := fs.String("dir", ".", "Siroq mediation workspace directory")
	openBrowser := fs.Bool("open", false, "Open Studio UI in the default browser")
	_ = fs.Parse(args)

	ws := workspace.NewManager(*dir)
	srv := server.New(ws)

	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	url := fmt.Sprintf("http://%s", *addr)
	log.Printf("Siroq Studio listening on %s (workspace: %s)", url, ws.GetDir())

	if *openBrowser {
		go func() {
			time.Sleep(300 * time.Millisecond)
			openURL(url)
		}()
	}

	errCh := make(chan error, 1)
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		log.Fatalf("server error: %v", err)
	case <-sigCh:
		log.Println("shutting down Siroq Studio...")
		_ = srv.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(ctx)
	}
}

func runExport(args []string) {
	fs := flag.NewFlagSet("export", flag.ExitOnError)
	dir := fs.String("dir", ".", "Siroq mediation workspace directory")
	out := fs.String("out", "", "Output directory (defaults to workspace dir)")
	_ = fs.Parse(args)

	ws := workspace.NewManager(*dir)
	p, _, err := ws.Load()
	if err != nil {
		log.Fatalf("failed to load mediation: %v", err)
	}
	res, err := ws.ExportSiroqBundle(p, *out)
	if err != nil {
		log.Fatalf("export failed: %v", err)
	}
	fmt.Printf("Exported Siroq mediation bundle in %s\n", res.OutputDir)
	for _, f := range res.Written {
		fmt.Printf("  [written]   %s\n", f)
	}
	for _, f := range res.Preserved {
		fmt.Printf("  [preserved] %s\n", f)
	}
}

func runValidate(args []string) {
	fs := flag.NewFlagSet("validate", flag.ExitOnError)
	dir := fs.String("dir", ".", "Siroq mediation workspace directory")
	_ = fs.Parse(args)

	ws := workspace.NewManager(*dir)
	p, _, err := ws.Load()
	if err != nil {
		log.Fatalf("failed to load mediation: %v", err)
	}
	val := model.Validate(p)
	for _, d := range val.Diagnostics {
		fmt.Printf("[%s] route=%s node=%s: %s\n", d.Severity, d.RouteID, d.NodeID, d.Message)
	}
	if !val.Valid {
		os.Exit(1)
	}
	fmt.Println("Validation passed.")
}

func runTest(args []string) {
	fs := flag.NewFlagSet("test", flag.ExitOnError)
	dir := fs.String("dir", ".", "Siroq mediation workspace directory")
	_ = fs.Parse(args)

	res := siroq.RunTests(context.Background(), *dir)
	if res.Output != "" {
		fmt.Print(res.Output)
	}
	if !res.Passed {
		if res.Error != "" {
			fmt.Fprintf(os.Stderr, "error: %s\n", res.Error)
		}
		os.Exit(1)
	}
}

func openURL(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

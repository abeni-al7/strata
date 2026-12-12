// Command strata analyses a git repository's history and shows hotspots,
// change coupling and knowledge risk in the browser.
//
//	strata [flags] [repo]            analyse and serve on 127.0.0.1
//	strata export [flags] [repo]     write a static snapshot (no source code)
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/abeni-al7/cool-proj/projects/strata/internal/scan"
	"github.com/abeni-al7/cool-proj/projects/strata/internal/server"
	"github.com/abeni-al7/cool-proj/projects/strata/web"
)

var version = "dev" // set with -ldflags "-X main.version=..."

type excludes []string

func (e *excludes) String() string     { return strings.Join(*e, ",") }
func (e *excludes) Set(v string) error { *e = append(*e, v); return nil }

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var err error
	if len(os.Args) > 1 && os.Args[1] == "export" {
		err = runExport(ctx, os.Args[2:])
	} else {
		err = runServe(ctx, os.Args[1:])
	}
	if err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, "strata:", err)
		os.Exit(1)
	}
}

func scanFlags(fset *flag.FlagSet) (*scan.Options, *excludes) {
	opt := &scan.Options{Version: version}
	var ex excludes
	fset.IntVar(&opt.MaxCommits, "max-commits", 100_000, "analyse at most this many recent commits (0 for all)")
	fset.StringVar(&opt.Name, "name", "", "display name for the repository (default: folder name)")
	fset.Var(&ex, "exclude", "glob to skip, matched against paths and folder names (repeatable)")
	return opt, &ex
}

func runServe(ctx context.Context, args []string) error {
	fset := flag.NewFlagSet("strata", flag.ExitOnError)
	opt, ex := scanFlags(fset)
	port := fset.Int("port", 7317, "port on 127.0.0.1 (falls back to a free port when taken)")
	noOpen := fset.Bool("no-open", false, "do not open the browser")
	fset.Usage = usage(fset, "strata [flags] [repo]")
	_ = fset.Parse(args)
	opt.Exclude, opt.Live = *ex, true

	res, err := timedScan(ctx, repoArg(fset), *opt)
	if err != nil {
		return err
	}
	defer res.Tree.Close()

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
	}
	addr := ln.Addr().(*net.TCPAddr)
	h, err := server.New(server.Config{
		Report: res.Report,
		Static: web.Dist(),
		Source: res.Tree,
		AllowedHosts: []string{
			fmt.Sprintf("127.0.0.1:%d", addr.Port),
			fmt.Sprintf("localhost:%d", addr.Port),
		},
	})
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second}
	url := fmt.Sprintf("http://127.0.0.1:%d/", addr.Port)
	fmt.Printf("Serving %s at %s (Ctrl+C to stop)\n", res.Report.Meta.Repo, url)
	if !*noOpen {
		openBrowser(url)
	}

	go func() {
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shut)
	}()
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func runExport(ctx context.Context, args []string) error {
	fset := flag.NewFlagSet("strata export", flag.ExitOnError)
	opt, ex := scanFlags(fset)
	out := fset.String("out", "strata-snapshot", "output folder")
	fset.Usage = usage(fset, "strata export [flags] [repo]")
	_ = fset.Parse(args)
	opt.Exclude, opt.Live = *ex, false

	res, err := timedScan(ctx, repoArg(fset), *opt)
	if err != nil {
		return err
	}
	res.Tree.Close() // a snapshot never contains source code

	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	if err := copyFS(*out, web.Dist()); err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(*out, "report.json"))
	if err != nil {
		return err
	}
	defer f.Close()
	if err := json.NewEncoder(f).Encode(res.Report); err != nil {
		return err
	}
	fmt.Printf("Wrote snapshot to %s. Serve it with any static host.\n", *out)
	return nil
}

func timedScan(ctx context.Context, repo string, opt scan.Options) (*scan.Result, error) {
	start := time.Now()
	fmt.Fprintf(os.Stderr, "Reading history of %s ...\n", repo)
	res, err := scan.Run(ctx, repo, opt)
	if err != nil {
		return nil, err
	}
	m := res.Report.Meta
	fmt.Fprintf(os.Stderr, "Analysed %d commits and %d files in %s", m.Commits, m.FilesAnalysed, time.Since(start).Round(time.Millisecond))
	if m.Truncated {
		fmt.Fprintf(os.Stderr, " (history capped at %d commits; raise --max-commits)", opt.MaxCommits)
	}
	fmt.Fprintln(os.Stderr)
	return res, nil
}

func repoArg(fset *flag.FlagSet) string {
	if fset.NArg() > 0 {
		return fset.Arg(0)
	}
	return "."
}

func usage(fset *flag.FlagSet, line string) func() {
	return func() {
		fmt.Fprintf(fset.Output(), "usage: %s\n\n", line)
		fset.PrintDefaults()
	}
}

// openBrowser runs the platform's opener with the URL as a plain argument.
func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err == nil {
		go func() { _ = cmd.Wait() }()
	}
}

func copyFS(dst string, src fs.FS) error {
	return fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == "." || d.Name() == ".gitkeep" {
			return err
		}
		target := filepath.Join(dst, filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		in, err := src.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	})
}

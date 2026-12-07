// Command fwatch polls a directory tree and prints debounced change events.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/reyshooter-90/fwatch-cli/watch"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "fwatch: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, out *os.File) error {
	flags := flag.NewFlagSet("fwatch", flag.ContinueOnError)
	debounce := flags.Duration("debounce", 200*time.Millisecond, "quiet period before a batch is emitted")
	interval := flags.Duration("interval", 100*time.Millisecond, "delay between directory walks")
	asJSON := flags.Bool("json", false, "emit each batch as a JSON array")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("usage: fwatch <dir> [--debounce 200ms]")
	}
	root, err := filepath.Abs(flags.Arg(0))
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(out)
	emit := func(events []watch.Event) {
		if *asJSON {
			_ = encoder.Encode(events)
			return
		}
		for _, ev := range events {
			fmt.Fprintf(out, "%-6s %s\n", ev.Op, ev.Path)
		}
	}
	prev, err := watch.Take(root)
	if err != nil {
		return err
	}
	debouncer := watch.NewDebouncer(*debounce, emit)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ticker := time.NewTicker(*interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			debouncer.Flush()
			return nil
		case <-ticker.C:
			next, err := watch.Take(root)
			if err != nil {
				return err
			}
			debouncer.Add(watch.Diff(prev, next))
			prev = next
			debouncer.Tick()
		}
	}
}

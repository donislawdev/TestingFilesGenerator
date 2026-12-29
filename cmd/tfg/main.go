// Command tfg generates test files and tells you how the system under test
// should react to them.
//
// This binary builds without CGO on every supported system. It must never
// import what draws the window - that would pull in a library with a network
// package in it, which this program promises not to carry.
package main

import (
	"context"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
)

func main() {
	// Ctrl+C and a CI timeout have to reach the generator, not only kill the
	// process. Without this the run dies mid file, leaving a partial file
	// behind and no manifest - so cleanup has nothing to work with and the
	// leftovers stay for good.
	//
	// The signal is watched through a channel rather than through
	// signal.NotifyContext, because that does not say which signal arrived and
	// the exit code table tells them apart. Every stop used to be reported as
	// Ctrl+C, so a CI job that timed out looked like somebody had cancelled it.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// This process is the command's own, so --memory holds the whole run and
	// not only its plan. Here and in the window's main, and nowhere a test
	// reaches - engine/processmemory.go says why.
	engine.OwnProcess()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	// Stored before the cancel that lets the run finish, so the value is
	// settled by the time the code below reads it.
	var ending atomic.Int64
	go func() {
		s, ok := <-signals
		if !ok {
			return
		}
		ending.Store(int64(cli.ExitForSignal(s)))
		cancel()
	}()

	code := cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr)

	// Only an ending the run itself reported as interrupted is rewritten. A
	// run that failed for its own reason keeps its own code.
	if code == cli.ExitInterrupted {
		if fromSignal := ending.Load(); fromSignal != 0 {
			code = int(fromSignal)
		}
	}
	os.Exit(code)
}

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"sync"

	"github.com/decred/dcrd/chaincfg/v3"
	"github.com/decred/dcrd/dcrutil/v4"
	"github.com/jholdstock/dcrmapper/crawler"
	"github.com/jholdstock/dcrmapper/server"
)

var (
	homeDir = dcrutil.AppDataDir("dcrmapper", false)
)

func run(ctx context.Context) error {

	// Parse CLI args.
	testnet := flag.Bool("testnet", false, "run on testnet")
	var listen, privateListen, domain string
	var globeOnly bool
	var publicMode bool
	var seedIP string
	flag.StringVar(&listen, "listen", "127.0.0.1:8111", "listen address:port")
	flag.StringVar(&privateListen, "private-listen", "", "separate loopback-only listener for private IP tools when -public is enabled")
	flag.StringVar(&domain, "domain", "localhost", "cookie domain")
	flag.BoolVar(&globeOnly, "globe-only", false, "serve only the Earth preview without initializing the crawler")
	flag.BoolVar(&publicMode, "public", false, "disable routes and interface features that expose individual node IPs")
	flag.StringVar(&seedIP, "seed-ip", "", "additional public node IP for the local crawler to verify")
	flag.Parse()
	if privateListen != "" {
		host, _, err := net.SplitHostPort(privateListen)
		if !publicMode || err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
			return fmt.Errorf("-private-listen requires -public and a loopback IP address")
		}
	}
	if seedIP != "" && net.ParseIP(seedIP) == nil {
		return fmt.Errorf("invalid seed IP %q", seedIP)
	}

	params := chaincfg.MainNetParams()
	if *testnet {
		params = chaincfg.TestNet3Params()
	}

	var mgr *crawler.Manager
	var err error
	if !globeOnly {
		seeds := append([]string(nil), seedIPs...)
		if seedIP != "" {
			seeds = append(seeds, seedIP)
		}
		mgr, err = crawler.New(homeDir, params, seeds)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to initialize crawler: %v\n", err)
			return err
		}
	}

	// Waitgroup for services to signal when they have shutdown cleanly.
	var wg sync.WaitGroup

	// La page s’ouvre tout de suite. Le premier passage du crawler ne bloque plus l’interface.
	err = server.Start(ctx, listen, privateListen, domain, mgr, !*testnet, publicMode, shutdownRequestChannel, &wg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize server: %v\n", err)
		requestShutdown()
		wg.Wait()
		return err
	}

	if mgr != nil {
		mgr.Start(ctx, &wg)
	}

	// Wait for shutdown tasks to complete before running deferred tasks and
	// returning.
	wg.Wait()

	return ctx.Err()
}

func main() {
	// Create a context that is cancelled when a shutdown request is received
	// through an interrupt signal.
	ctx := withShutdownCancel(context.Background())
	go shutdownListener()

	// Run until error is returned, or shutdown is requested.
	if err := run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		os.Exit(1)
	}
}

// Package main is the entry point for the Janus ping tool.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/keremgok/janus/internal/cli"
	"github.com/keremgok/janus/internal/config"
	"github.com/keremgok/janus/internal/network"
	"github.com/keremgok/janus/internal/output"
	"github.com/keremgok/janus/internal/ping"
	"github.com/keremgok/janus/internal/stats"
)

// Exit codes
const (
	ExitSuccess     = 0
	ExitError       = 1
	ExitPartial     = 2
	ExitUsageError  = 64
	ExitNoRoute     = 65
	ExitHostUnknown = 68
	ExitPermission  = 69
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	// Parse arguments
	cfg, err := cli.ParseArgs(args)
	if err != nil {
		if err == cli.ErrListInterfaces {
			return listInterfaces(stdout, stderr)
		}
		cli.PrintUsageError(err.Error())
		return ExitUsageError
	}
	
	// Validate configuration
	if err := cfg.Validate(); err != nil {
		cli.PrintUsageError(err.Error())
		return ExitUsageError
	}
	
	// Resolve target
	target := cfg.Targets[0] // For now, handle single target
	targetIP, err := network.ResolveTarget(target, cfg.IPVersion)
	if err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return ExitHostUnknown
	}
	
	// Create pinger based on mode
	var pinger ping.Pinger
	
	switch cfg.Mode {
	case config.ModeICMP:
		pinger, err = ping.NewICMPPinger(targetIP, target, cfg.PayloadSize, cfg.TTL, cfg.Timeout)
		if err != nil {
			// Try falling back to TCP or UDP if unprivileged
			if !cfg.Privileged {
				fmt.Fprintf(stderr, "Warning: ICMP requires privileges. Falling back to TCP mode.\n")
				cfg.Mode = config.ModeTCP
				if cfg.Port == 0 {
					cfg.Port = 80
				}
				pinger, err = ping.NewTCPPinger(targetIP, target, cfg.Port, cfg.Timeout)
			}
			if err != nil {
				fmt.Fprintf(stderr, "Error: Failed to create pinger: %v\n", err)
				return ExitPermission
			}
		}
	case config.ModeTCP:
		pinger, err = ping.NewTCPPinger(targetIP, target, cfg.Port, cfg.Timeout)
	case config.ModeUDP:
		pinger, err = ping.NewUDPPinger(targetIP, target, cfg.Port, cfg.PayloadSize, cfg.Timeout)
	}
	
	if err != nil {
		fmt.Fprintf(stderr, "Error: Failed to create pinger: %v\n", err)
		return ExitError
	}
	defer pinger.Close()
	
	// Set interface if specified
	if cfg.Interface != "" {
		iface, err := network.GetInterfaceByName(cfg.Interface)
		if err != nil {
			fmt.Fprintf(stderr, "Error: %v\n", err)
			return ExitError
		}
		if err := pinger.SetInterface(iface); err != nil {
			fmt.Fprintf(stderr, "Error: Failed to set interface: %v\n", err)
			return ExitError
		}
	}
	
	// Set source IP if specified
	if cfg.SourceIP != nil {
		if err := pinger.SetSourceIP(cfg.SourceIP); err != nil {
			fmt.Fprintf(stderr, "Error: Failed to set source IP: %v\n", err)
			return ExitError
		}
	}
	
	// Setup output
	var outWriter io.Writer = stdout
	var outFile *os.File
	
	if cfg.OutputFile != "" {
		outFile, err = os.Create(cfg.OutputFile)
		if err != nil {
			fmt.Fprintf(stderr, "Error: Failed to create output file: %v\n", err)
			return ExitError
		}
		defer outFile.Close()
		outWriter = outFile
	}
	
	formatter := output.NewFormatter(cfg.Format, cfg)
	collector := stats.NewCollector()
	
	// Print header
	if !cfg.Quiet {
		header := formatter.FormatHeader(cfg, targetIP.String())
		if header != "" {
			fmt.Fprint(outWriter, header)
		}
	}
	
	// Setup context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	// Handle signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	go func() {
		<-sigChan
		cancel()
	}()
	
	// Setup deadline if specified
	if cfg.Deadline > 0 {
		deadlineCtx, deadlineCancel := context.WithTimeout(ctx, cfg.Deadline)
		defer deadlineCancel()
		ctx = deadlineCtx
	}
	
	// Ping loop
	count := 0
	for {
		select {
		case <-ctx.Done():
			goto done
		default:
		}
		
		result, err := pinger.Ping(ctx)
		if err != nil {
			fmt.Fprintf(stderr, "Error: %v\n", err)
		}
		
		collector.Add(result)
		
		if !cfg.Quiet {
			line := formatter.FormatResult(result)
			if line != "" {
				fmt.Fprintln(outWriter, line)
			}
		}
		
		count++
		if cfg.Count > 0 && count >= cfg.Count {
			break
		}
		
		// Wait for interval
		select {
		case <-ctx.Done():
			goto done
		case <-time.After(cfg.Interval):
		}
	}

done:
	// Print statistics
	statistics := collector.Statistics()
	statsOutput := formatter.FormatStats(statistics, target)
	fmt.Fprint(outWriter, statsOutput)
	
	// Determine exit code
	if statistics.PacketsReceived == 0 {
		return ExitError
	}
	if statistics.PacketLoss > 0 {
		return ExitPartial
	}
	return ExitSuccess
}

func listInterfaces(stdout, stderr io.Writer) int {
	interfaces, err := network.ListInterfaces()
	if err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return ExitError
	}
	
	fmt.Fprint(stdout, network.FormatInterfaceList(interfaces))
	return ExitSuccess
}

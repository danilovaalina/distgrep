package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"distgrep/internal/grep"
	"distgrep/internal/master"
	"distgrep/internal/worker"
)

func main() {
	cfg, err := parseConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
		os.Exit(1)
	}

	if cfg.Mode == "worker" {
		port := strings.TrimPrefix(cfg.Address, ":")

		log.Printf("Starting worker on port %s...", port)
		err = worker.RunServer(port)
		if err != nil {
			log.Fatalf("Worker failed: %v", err)
		}
	} else {
		log.Printf("Master searching for '%s' across %d nodes", cfg.Pattern, len(cfg.Nodes))

		// Передаем опции и список нод в логику мастера
		err = master.SearchCluster(cfg.Nodes, grep.Options{
			Pattern:    cfg.Pattern,
			After:      cfg.After,
			Before:     cfg.Before,
			Count:      cfg.Count,
			IgnoreCase: cfg.IgnoreCase,
			Invert:     cfg.Invert,
			Fixed:      cfg.Fixed,
			LineNum:    cfg.LineNum,
		}, cfg.Filename)
		if err != nil {
			log.Fatalf("Search failed: %v", err)
		}
	}
}

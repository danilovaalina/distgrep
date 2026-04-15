package main

import (
	"flag"
	"fmt"
	"strings"
)

type Config struct {
	// Grep опции
	Pattern    string
	After      int
	Before     int
	Count      bool
	IgnoreCase bool
	Invert     bool
	Fixed      bool
	LineNum    bool
	Filename   string

	// Параметры распределения
	Mode    string
	Address string
	Nodes   []string
}

func parseConfig() (*Config, error) {
	conf := &Config{}

	flag.StringVar(&conf.Mode, "mode", "master", "Run mode: master or worker")
	flag.StringVar(&conf.Address, "addr", ":50051", "Worker address to listen on")
	nodesStr := flag.String("nodes", "", "Comma-separated list of worker addresses")

	flag.IntVar(&conf.After, "A", 0, "Lines after match")
	flag.IntVar(&conf.Before, "B", 0, "Lines before match")
	flag.BoolVar(&conf.Count, "c", false, "Print only count")
	flag.BoolVar(&conf.IgnoreCase, "i", false, "Ignore case")
	flag.BoolVar(&conf.Invert, "v", false, "Invert match")
	flag.BoolVar(&conf.Fixed, "F", false, "Fixed string pattern")
	flag.BoolVar(&conf.LineNum, "n", false, "Show line numbers")

	flag.Parse()

	if *nodesStr != "" {
		conf.Nodes = strings.Split(*nodesStr, ",")
	}

	args := flag.Args()
	if conf.Mode == "master" {
		if len(args) < 1 {
			return nil, fmt.Errorf("missing pattern")
		}
		conf.Pattern = args[0]
		if len(args) == 2 {
			conf.Filename = args[1]
		}
	}

	return conf, nil
}

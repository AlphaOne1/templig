// SPDX-FileCopyrightText: 2026 The templig contributors.
// SPDX-License-Identifier: MPL-2.0

// Package main of the advanced overlay example.
// This example demonstrates how overlays interact with merge keys and the !replace tag.
package main

import (
	"fmt"

	"github.com/AlphaOne1/templig"
)

// Service holds the settings of a service.
type Service struct {
	Name    string `yaml:"name"`
	Timeout int    `yaml:"timeout"`
	Retries int    `yaml:"retries"`
}

// Database holds the connection settings of a database.
type Database struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	URL  string `yaml:"url"`
}

// Config is the configuration structure that is to be filled by templig.
type Config struct {
	Defaults Service  `yaml:"defaults"`
	Service  Service  `yaml:"service"`
	Servers  []string `yaml:"servers"`
	Database Database `yaml:"database"`
}

// readConfig reads the base configuration with the production overlay.
func readConfig() (*templig.Config[Config], error) {
	return templig.FromFile[Config](
		"my_config.yaml",
		"my_prod_overlay.yaml",
	)
}

// main reads a configuration with an overlay and prints the merged result.
func main() {
	c, confErr := readConfig()

	fmt.Printf("read errors: %v\n", confErr)

	if confErr == nil {
		fmt.Printf("Service:  %+v\n", c.Get().Service)
		fmt.Printf("Servers:  %v\n", c.Get().Servers)
		fmt.Printf("Database: %+v\n", c.Get().Database)
	}
}

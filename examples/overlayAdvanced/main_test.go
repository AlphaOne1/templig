// SPDX-FileCopyrightText: 2026 The templig contributors.
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"os"
	"reflect"
	"testing"
)

func TestMainGood(t *testing.T) {
	t.Parallel()

	os.Args = []string{"main"}

	main()
}

func TestReadConfig(t *testing.T) {
	t.Parallel()

	config, err := readConfig()

	if err != nil {
		t.Fatalf("could not read configuration: %v", err)
	}

	// the merge key of service refers to the merged defaults
	if want := (Service{Name: "svc", Timeout: 30, Retries: 3}); config.Get().Service != want {
		t.Errorf("wanted service %+v, but got %+v", want, config.Get().Service)
	}

	// !replace replaces instead of concatenating
	if want := []string{"prod1.example.com"}; !reflect.DeepEqual(config.Get().Servers, want) {
		t.Errorf("wanted servers %v, but got %v", want, config.Get().Servers)
	}

	// !replace replaces instead of merging, host and port are gone
	if want := (Database{URL: "postgres://db.prod/app"}); config.Get().Database != want {
		t.Errorf("wanted database %+v, but got %+v", want, config.Get().Database)
	}
}

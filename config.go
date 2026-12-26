// SPDX-FileCopyrightText: 2026 The templig contributors.
// SPDX-License-Identifier: MPL-2.0

// Package templig is the main package of the configuration library.
package templig

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"text/template"

	"go.yaml.in/yaml/v4"
)

var (
	// ErrNoConfigReaders indicates that no configuration readers were provided to the function.
	ErrNoConfigReaders = errors.New("no configuration readers given")

	// ErrNoConfigPaths indicates that no configuration file paths were provided where at least one is required.
	ErrNoConfigPaths = errors.New("no configuration paths given")

	// ErrNoSecretRegexp indicates that no secret regular expression was provided where one is required.
	ErrNoSecretRegexp = errors.New("no secret regular expression given")
)

// Validator is the interface to facilitate validity checks on configuration types.
type Validator interface {
	// Validate is used to Validate a configuration.
	Validate() error
}

type source struct {
	fileName string
	reader   io.Reader
}

func (s source) Reader() (io.ReadCloser, error) {
	if s.reader != nil {
		return io.NopCloser(s.reader), nil
	}

	if s.fileName != "" {
		r, err := os.Open(s.fileName)

		if err != nil {
			return nil, fmt.Errorf("could not open config file: %w", err)
		}

		return r, nil
	}

	return nil, errors.Join(ErrNoConfigPaths, ErrNoConfigReaders)
}

// Config is the generic structure holding the configuration information for the specified type.
type Config[T any] struct {
	content  T
	secretRE *regexp.Regexp
	sources  []source
	values   map[string]any
}

// configurable defines an interface for managing configuration sources, adding key-value pairs,
// and setting secret patterns. It is used to conveniently configure the Config structure as directly operating
// on it would cause all functional options to be amended with the generic type.
type configurable interface {
	SetSecretRE(newSecretRE *regexp.Regexp) error
	addSources(sources ...source) error
	addValue(key string, val any) error
}

// Option defines a functional option for configuring a Config instance.
// It applies modifications or settings to the Config.
type Option func(configurable) error

// WithSecretRE returns an Option to set the regular expression used for hiding secrets in the configuration.
func WithSecretRE(re *regexp.Regexp) Option {
	return func(c configurable) error {
		return c.SetSecretRE(re)
	}
}

func (c *Config[T]) addSources(sources ...source) error {
	if len(sources) == 0 {
		return errors.Join(ErrNoConfigPaths, ErrNoConfigReaders)
	}

	newSources := make([]source, len(c.sources)+len(sources))

	copy(newSources, c.sources)

	for i, j := len(c.sources), 0; j < len(sources); i, j = i+1, j+1 {
		newSources[i] = sources[j]
	}

	c.sources = newSources

	return nil
}

// WithFile creates an Option to specify file paths as configuration sources for the Config instance.
func WithFile(fileNames ...string) Option {
	return func(c configurable) error {
		if len(fileNames) == 0 {
			return ErrNoConfigPaths
		}

		sources := make([]source, len(fileNames))

		for i := range fileNames {
			sources[i] = source{fileName: fileNames[i]}
		}

		return c.addSources(sources...)
	}
}

// WithReader creates an Option that adds the provided io.Reader instances as configuration sources.
func WithReader(readers ...io.Reader) Option {
	return func(c configurable) error {
		if len(readers) == 0 {
			return ErrNoConfigReaders
		}

		sources := make([]source, len(readers))

		for i := range readers {
			sources[i] = source{reader: readers[i]}
		}

		return c.addSources(sources...)
	}
}

func (c *Config[T]) addValue(key string, value any) error {
	c.values[key] = value

	return nil
}

// WithValue creates an Option that sets a key-value pair in the configuration's values map.
func WithValue(key string, value any) Option {
	return func(c configurable) error {
		return c.addValue(key, value)
	}
}

// New creates a new Config instance of type T using the provided options and
// returns it along with any errors encountered.
func New[T any](opts ...Option) (*Config[T], error) {
	c := new(Config[T])
	c.values = make(map[string]any)

	if err := c.SetSecretRE(SecretRE); err != nil {
		return nil, err
	}

	var errs []error

	for _, opt := range opts {
		if err := opt(c); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	if err := c.readSources(); err != nil {
		return nil, err
	}

	return c, nil
}

// Get gives a pointer to the deserialized configuration. Get does not load the configuration anew and
// is principally inexpensive to call.
func (c *Config[T]) Get() *T {
	return &c.content
}

// readSources processes all configuration sources, deserializes their content, and
// validates the resulting configuration.
func (c *Config[T]) readSources() error {
	if len(c.sources) == 0 {
		return errors.Join(ErrNoConfigPaths, ErrNoConfigReaders)
	}

	var decodeErr error
	var validateErr error

	if len(c.sources) == 1 {
		// to optimize the most common case of a single reader, we do not need to
		// go over the yaml.Node structure first.
		decodeErr = func() error {
			r, err := c.sources[0].Reader()

			if err != nil {
				return err
			}

			defer func() { _ = r.Close() }()

			return c.fromSingle(r)
		}()
	} else {
		nodes := make([]*yaml.Node, 0, len(c.sources))

		for _, v := range c.sources {
			node, err := func() (*yaml.Node, error) {
				r, err := v.Reader()

				if err != nil {
					return nil, err
				}

				defer func() { _ = r.Close() }()

				return c.toNode(r)
			}()

			if err != nil {
				return err
			}

			// an empty source contributes nothing to the merged configuration
			if node != nil {
				nodes = append(nodes, node)
			}
		}

		if len(nodes) == 0 {
			// all sources were empty, behave like reading a single empty source
			return fmt.Errorf("could not parse configuration: %w", io.EOF)
		}

		merged, mergeErr := MergeYAMLNodes(nodes...)

		if mergeErr != nil {
			return mergeErr
		}

		decodeErr = merged.Decode(&c.content)
	}

	if decodeErr == nil {
		validateErr = c.Validate()
	}

	if resultErr := errors.Join(decodeErr, validateErr); resultErr != nil {
		return resultErr
	}

	return nil
}

// fromSingle reads a configuration from the single given io.Reader and
// runs - if necessary - the contained template functions.
// It does not retain a node structure needed as a base for merges with other configurations.
func (c *Config[T]) fromSingle(r io.Reader) error {
	fileContent, err := io.ReadAll(r)

	if err != nil {
		return fmt.Errorf("could not read from reader: %w", err)
	}

	var tmpl *template.Template

	if tmpl, err = template.
		New("config").
		Funcs(templigFunctions()).
		Parse(string(fileContent)); err != nil {
		return fmt.Errorf("could not parse template: %w", err)
	}

	var b bytes.Buffer

	if err = tmpl.Execute(&b, map[string]any{"Values": c.values}); err != nil {
		return fmt.Errorf("could not execute template: %w", err)
	}

	if decodeErr := yaml.NewDecoder(&b).Decode(&c.content); decodeErr != nil {
		return fmt.Errorf("could not parse configuration: %w", decodeErr)
	}

	return nil
}

// toNode reads the given io.Reader, runs the contained template functions and returns
// the resulting node structure. Empty sources result in a nil node.
func (c *Config[T]) toNode(r io.Reader) (*yaml.Node, error) {
	opts := make([]Option, 0, len(c.values)+1)
	opts = append(opts, WithReader(r))

	for k, v := range c.values {
		opts = append(opts, WithValue(k, v))
	}

	nodeConfig, nodeErr := New[yaml.Node](opts...)

	if errors.Is(nodeErr, io.EOF) {
		return nil, nil
	}

	if nodeErr != nil {
		return nil, nodeErr
	}

	return nodeConfig.Get(), nil
}

// Validate checks if the configuration is valid if the content fulfills the Validator interface.
func (c *Config[T]) Validate() error {
	if v, ok := any(&c.content).(Validator); ok {
		if err := v.Validate(); err != nil {
			return fmt.Errorf("validation failed: %w", err)
		}
	}

	return nil
}

// To writes a configuration to the given io.Writer.
func (c *Config[T]) To(w io.Writer) error {
	enc := yaml.NewEncoder(w)
	err := wrapError("could not encode configuration", enc.Encode(&c.content))
	encCloseErr := enc.Close()

	return errors.Join(err, encCloseErr)
}

// ToFile saves a configuration to a file with the given name, replacing it in case. As configuration files
// also may contain secrets, the access right are initially set to only the owner. Preexisting files keep
// their original access rights.
func (c *Config[T]) ToFile(path string) error {
	const NewFilePermissions = 0600

	f, err := os.OpenFile(filepath.Clean(path), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, NewFilePermissions)

	if err != nil {
		return fmt.Errorf("could not create file %s: %w", path, err)
	}

	writeErr := c.To(f)
	closeErr := wrapError("could not close file "+path, f.Close())

	return errors.Join(writeErr, closeErr)
}

// ToSecretsHidden writes the configuration to the given io.Writer and hides secret values using [SecretRE] of the
// initialization time of the instance if not set to another value using `SetSecretRE`.
// Strings are replaced with the number of * corresponding to their length.
// Substructures containing secrets are replaced with a single '*'.
// The following example
//
//	id: id0
//	secrets:
//	  - secret0
//	  - secret1
//
// thus will be replaced by
//
//	id: id0
//	secrets: '*'
func (c *Config[T]) ToSecretsHidden(w io.Writer) error {
	var writeErr error
	var encCloseErr error
	node := yaml.Node{}

	encodeErr := node.Encode(&c.content)

	if encodeErr == nil {
		HideSecrets(&node, true, c.secretRE)

		enc := yaml.NewEncoder(w)
		writeErr = enc.Encode(node)
		encCloseErr = enc.Close()
	}

	return errors.Join(encodeErr, writeErr, encCloseErr)
}

// ToSecretsHiddenStructured writes the configuration to the given io.Writer and hides
// secret values using the [SecretRE] of the initialization time of the instance if not
// set to another value using `SetSecretRE`.
// Strings are replaced with the number of * corresponding to their length.
// Substructures containing secrets are replaced with a corresponding structure of '*'.
// The following example
//
//	id: id0
//	secrets:
//	  - secret0
//	  - secret1
//
// thus will be replaced by
//
//	id: id0
//	secrets:
//	  - '*******'
//	  -' *******'
func (c *Config[T]) ToSecretsHiddenStructured(w io.Writer) error {
	var writeErr error
	var encCloseErr error
	node := yaml.Node{}

	encodeErr := node.Encode(&c.content)

	if encodeErr == nil {
		HideSecrets(&node, false, c.secretRE)

		enc := yaml.NewEncoder(w)
		writeErr = enc.Encode(node)
		encCloseErr = enc.Close()
	}

	return errors.Join(encodeErr, writeErr, encCloseErr)
}

// SecretRE returns a copy of the regular expression used for hiding secrets of that specific instance.
func (c *Config[T]) SecretRE() *regexp.Regexp {
	if c.secretRE == nil {
		return nil
	}

	tmp := *c.secretRE

	return &tmp
}

// SetSecretRE sets the regular expression to be used for hiding secrets of that specific instance. It must not be nil.
func (c *Config[T]) SetSecretRE(re *regexp.Regexp) error {
	if re == nil {
		return ErrNoSecretRegexp
	}

	c.secretRE = re

	return nil
}

//
// Convenience Wrappers
//

// From is a convenience wrapper that reads a configuration from the given set of io.Reader.
func From[T any](readers ...io.Reader) (*Config[T], error) {
	return New[T](WithReader(readers...))
}

// FromFile is a convenience wrapper that loads a series of configuration files. The first file is considered the base,
// all others are loaded on top of that one using the [MergeYAMLNodes] functionality.
func FromFile[T any](paths ...string) (*Config[T], error) {
	return New[T](WithFile(paths...))
}

// FromFiles is a convenience wrapper that loads a series of configuration files. The first file is considered the base,
// all others are loaded on top of that one using the [MergeYAMLNodes] functionality.
//
// Deprecated: As of version 'v0.6.0' this function is deprecated and will be removed in the next major release.
//
//go:fix inline
func FromFiles[T any](paths []string) (*Config[T], error) {
	return FromFile[T](paths...)
}

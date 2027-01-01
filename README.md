<!-- SPDX-FileCopyrightText: 2026 The templig contributors.
     SPDX-License-Identifier: MPL-2.0
-->

<!-- markdownlint-disable MD013 MD033 MD041 -->
<p align="center">
    <img src="templig_logo.svg" width="25%" alt="Logo"><br>
    <a href="https://github.com/AlphaOne1/templig/blob/HEAD/go.mod"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://img.shields.io/github/go-mod/go-version/AlphaOne1/templig"
             alt="Go Version">
    </a>
    <a href="https://github.com/AlphaOne1/templig/releases"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://img.shields.io/github/v/release/AlphaOne1/templig"
             alt="Latest Release">
    </a>
    <a href="https://github.com/AlphaOne1/templig/actions/workflows/test.yml"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://github.com/AlphaOne1/templig/actions/workflows/test.yml/badge.svg"
             alt="Test Pipeline Result">
    </a>
    <a href="https://github.com/AlphaOne1/templig/actions/workflows/github-code-scanning/codeql"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://github.com/AlphaOne1/templig/actions/workflows/github-code-scanning/codeql/badge.svg"
             alt="CodeQL Pipeline Result">
    </a>
    <a href="https://github.com/AlphaOne1/templig/actions/workflows/security.yml"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://github.com/AlphaOne1/templig/actions/workflows/security.yml/badge.svg"
             alt="Security Pipeline Result">
    </a>
    <!-- RepositoryID from https://api.github.com/repos/AlphaOne1/templig, field id -->
    <a href="https://github.com/AlphaOne1/templig/actions/workflows/scorecard.yml"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://img.shields.io/endpoint?url=https://gist.githubusercontent.com/AlphaOne1/0f47fabbef81ed7bcc00e34da9d5d78a/raw/goreca-900367890-classic-badge.json"
             alt="Go Report Card">
    </a>
    <a href="https://app.codecov.io/gh/AlphaOne1/templig"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://codecov.io/gh/AlphaOne1/templig/graph/badge.svg"
             alt="Code Coverage">
    </a>
    <a href="https://coderabbit.ai"
       rel="external noopener noreferrer"
       target="_blank">
       <img src="https://img.shields.io/coderabbit/prs/github/AlphaOne1/templig"
            alt="CodeRabbit Reviews">
    </a>
    <a href="https://www.bestpractices.dev/projects/9789"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://www.bestpractices.dev/projects/9789/badge"
             alt="OpenSSF Best Practices">
    </a>
    <a href="https://www.bestpractices.dev/projects/9789"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://www.bestpractices.dev/projects/9789/baseline"
             alt="OpenSSF Baseline">
    </a>
    <a href="https://scorecard.dev/viewer/?uri=github.com/AlphaOne1/templig"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://api.scorecard.dev/projects/github.com/AlphaOne1/templig/badge"
             alt="OpenSSF Scorecard">
    </a>
    <a href="https://api.reuse.software/info/github.com/AlphaOne1/templig"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://api.reuse.software/badge/github.com/AlphaOne1/templig"
             alt="REUSE compliance">
    </a>
    <a href="https://slsa.dev"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://slsa.dev/images/gh-badge-level3.svg"
             alt="SLSA Level 3">
    </a>
    <a href="https://app.fossa.com/projects/git%2Bgithub.com%2FAlphaOne1%2Ftemplig?ref=badge_shield&issueType=license"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://app.fossa.com/api/projects/git%2Bgithub.com%2FAlphaOne1%2Ftemplig.svg?type=shield&issueType=license"
            alt="FOSSA License Status">
    </a>
    <a href="https://app.fossa.com/projects/git%2Bgithub.com%2FAlphaOne1%2Ftemplig?ref=badge_shield&issueType=security"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://app.fossa.com/api/projects/git%2Bgithub.com%2FAlphaOne1%2Ftemplig.svg?type=shield&issueType=security"
             alt="FOSSA Security Status">
    </a>
    <a href="https://pkg.go.dev/github.com/AlphaOne1/templig"
       rel="external noopener noreferrer"
       target="_blank">
        <img src="https://pkg.go.dev/badge/github.com/AlphaOne1/templig.svg"
             alt="Go Reference">
    </a>
</p>
<!-- markdownlint-enable MD013 MD033 MD041 -->

templig
=======

*templig* (pronounced [ˈtɛmplɪç]) is a non-intrusive configuration library that utilizes the text-templating
engine of Go and the functions best known from [Helm](https://github.com/helm/helm) charts, originating from
[Masterminds/sprig](https://github.com/Masterminds/sprig).

Its primary goal is to enable dynamic configuration files that have access to the system environment to fill
information using functions like `env` and `read`. To facilitate different environments, overlays can be defined
that amend a base configuration with environment-specific attributes and changes.
Configurations that implement the `Validator` interface also have automated checking enabled upon loading.

This is not the first configuration library and surely will not be the last. There exist alternatives, the most
elaborate of them may be [viper](https://github.com/spf13/viper). The difference to basically all of these is that
they burden the developer to provide all the means to gather the configuration information. So if the developer
does not foresee a means to read a value from the environment, a user cannot use this. *templig* turns that
around and gives the developers a simple interface to do what they want—read a config—and gives the users the means
to compile their configuration in whatever way they see fit. Experience shows that the target system environments can
be extremely diverse, and limiting the possibilities of end users directly limits the spectrum of application.

Installation
------------

To install *templig*, you can use the following command:

```bash
$ go get github.com/AlphaOne1/templig
```

Builds are secured with SLSA Level 3 provenance via slsa-framework/slsa-github-generator.
The downloaded source archive together with the provenance file `multiple.intoto.jsonl`
can be verified using the [slsa-verifier](https://github.com/slsa-framework/slsa-verifier/)
(replace the `<VERSION>` with the one you actually downloaded):

```bash
$ slsa-verifier verify-artifact templig-src-v<VERSION>.tar.gz \
    --provenance-path multiple.intoto.jsonl                   \
    --source-uri github.com/AlphaOne1/templig                 \
    --source-tag v<VERSION>
```


Getting Started
---------------

### Simple Case

Having a configuration file like the following:

```yaml
id:   23
name: Interesting Name
```

The code to read that file would look like this:

```go
package main

import (
	"fmt"

	"github.com/AlphaOne1/templig"
)

// Config is the configuration structure
type Config struct {
	ID   int    `yaml:"id"`
	Name string `yaml:"name"`
}

// main will read and display the configuration
func main() {
	c, confErr := templig.FromFile[Config]("my_config.yaml")

	fmt.Printf("read errors: %v\n", confErr)

	if confErr == nil {
		fmt.Printf("ID:   %v\n", c.Get().ID)
		fmt.Printf("Name: %v\n", c.Get().Name)
	}
}
```

The `Get` method gives a pointer to the internally held Config structure that the user supplied. The pointer is always
non-nil, so additional nil-checks are not necessary. Running that program would give:

```text
read errors: <nil>
ID:   23
Name: Interesting Name
```

The complete example can be found [here](examples/simple).


### Reading with Overlays

Having a base configuration file `my_config.yaml` like the following:

```yaml
id:   23
name: Interesting DevName
```

and a file that contains specific configuration for e.g., the production environment `my_prod_overlay.yaml`:

```yaml
name: Important ProdName
```

The code to read those files would look like this:

```go
package main

import (
	"fmt"

	"github.com/AlphaOne1/templig"
)

// Config is the configuration structure
type Config struct {
	ID   int    `yaml:"id"`
	Name string `yaml:"name"`
}

// main will read and display the configuration
func main() {
	c, confErr := templig.FromFile[Config](
		"my_config.yaml",
		"my_prod_overlay.yaml",
	)

	fmt.Printf("read errors: %v\n", confErr)

	if confErr == nil {
		fmt.Printf("ID:   %v\n", c.Get().ID)
		fmt.Printf("Name: %v\n", c.Get().Name)
	}
}
```

That way, the different configuration files are read in order, with the first one as the base. Every additional file
gives changes to all the ones read before. In this example, changing the name. Running this program would give:

```text
read errors: <nil>
ID:   23
Name: Important ProdName
```

As expected, the value of `Name` was replaced by the one provided in overlay configuration.
The complete example can be found [here](examples/overlay).

#### Merging Rules

Overlays are merged following these rules:

* Mappings are merged recursively, values of later sources replace those of earlier ones. Keys are compared by type
  and value, e.g., `1` and `0x1` are the same key, `1` and `"1"` are not.
* Sequences are concatenated.
* Sequences and mappings tagged with `!replace` replace the nodes they overlay, regardless of their kind, instead of
  being merged with them. The tag is valid on sequences and mappings only, it has no effect in the first source.
* `null` replaces and is replaced by values of any kind. An overlay can thus clear a value by setting it to `null`;
  the key itself is kept.
* Empty sources are skipped.
* Anchors and aliases can only be used within the same source. An alias refers to the merged node: if an overlay
  changes an anchored node, all aliases of it see the change. Overlaying an alias itself detaches it from its anchor.
* Merge keys (`<<`) are resolved with the merged content of the mapping they refer to. They take the precedence of
  the source they are defined in: later sources take precedence over earlier ones and, within one source, explicitly
  given keys over merged ones.

The following example shows the effect of aliases and merge keys:

```yaml
# my_config.yaml
defaults: &defaults
  timeout: 10
  retries: 3
service:
  <<: *defaults
  name: svc
```

```yaml
# my_prod_overlay.yaml
defaults:
  timeout: 30
```

Here, `service.timeout` is `30`, as the merge key of `service` refers to the merged `defaults`.

The `!replace` tag replaces sequences or mappings instead of merging them:

```yaml
# my_config.yaml
servers:
  - dev1.example.com
  - dev2.example.com
database:
  host: localhost
  port: 5432
```

```yaml
# my_prod_overlay.yaml
servers: !replace
  - prod1.example.com
database: !replace
  url: postgres://db.prod/app
```

This results in `servers` containing only `prod1.example.com` and `database` containing only `url`.
The complete example can be found [here](examples/overlayAdvanced).

The same rules apply to [MergeYAMLNodes](https://pkg.go.dev/github.com/AlphaOne1/templig#MergeYAMLNodes), which merges
an arbitrary number of `yaml.Node` structures.


### Template Functionality
#### Overview

*templig* supports templating the configuration files. In addition to the basic templating functions provided by the Go
`text/template` library, *templig* includes the functions from [sprig](http://github.com/Masterminds/sprig), which are perhaps best known for
their use in [Helm](https://github.com/helm/helm) charts. On top of that, the following functions are provided for
convenience:

| Function | Description                                                         | Example                            |
|----------|---------------------------------------------------------------------|------------------------------------|
| arg      | reads the value of the command line argument with the given name    | [Link](examples/templating/arg)    |
| hasArg   | true if an argument with the given name is present, false otherwise | [Link](examples/templating/hasArg) |
| required | checks that its second argument is not zero length or nil           | [Link](examples/templating/value)  |
| read     | reads the content of a file                                         | [Link](examples/templating/read)   |

The expansion of the templated parts is done __before__ overlaying takes place. Any errors of templating will thus be
displayed in their respective source locations.


#### Reading Environment

Having a templated configuration file like this one:

```yaml
id:   23
name: Interesting Name
pass: {{ env "PASSWORD" | required "password required" | quote }}
```

or this one:

```yaml
id:   23
name: Interesting Name
pass: {{ read "pass.txt" | required "password required" | quote }}
```

One can see the templating code between the double curly braces `{{` and `}}`.
The following program is essentially the same as in the [Simple Case](#simple-case).
It just adds the `pass` field to the configuration:

```go
package main

import (
	"fmt"
	"strings"

	"github.com/AlphaOne1/templig"
)

// Config is the configuration structure
type Config struct {
	ID   int    `yaml:"id"`
	Name string `yaml:"name"`
	Pass string `yaml:"pass"`
}

// main will read and display the configuration
func main() {
	c, confErr := templig.FromFile[Config]("my_config.yaml")

	fmt.Printf("read errors: %v\n", confErr)

	if confErr == nil {
		fmt.Printf("ID:   %v\n", c.Get().ID)
		fmt.Printf("Name: %v\n", c.Get().Name)
		fmt.Printf("Pass: %v\n", strings.Repeat("*", len(c.Get().Pass)))
	}
}
```

#### Using Custom Values

So far, the cases involved the convenience wrappers provided by *templig*. Beneath that layer there is a standard
functional options pattern to generate a *templig* configuration. All options start with the `With` prefix.

So far, it was not possible for programmers to provide their own values to the configuration other than defining custom
environment variables. To address this shortcoming, custom values are introduced that allow the configuration to
get that information via the `.Values` variable.

Having a templated configuration file like this one:

```yaml
id:   23
name: Interesting Name
pass: {{ .Values.pass | required "password value required" | quote }}
```

One can see the templating code between the double curly braces `{{` and `}}`.
The following program is essentially the same as in the [Simple Case](#simple-case).
It just adds the `pass` field to the configuration:

```go
package main

import (
	"fmt"
	"strings"

	"github.com/AlphaOne1/templig"
)

// Config is the configuration structure
type Config struct {
	ID   int    `yaml:"id"`
	Name string `yaml:"name"`
	Pass string `yaml:"pass"`
}

// main will read and display the configuration
func main() {
	c, confErr := templig.New[Config](
		templig.WithFile("my_config.yaml"),
		templig.WithValue("pass", "secret"))

	fmt.Printf("read errors: %v\n", confErr)

	if confErr == nil {
		fmt.Printf("ID:   %v\n", c.Get().ID)
		fmt.Printf("Name: %v\n", c.Get().Name)
		fmt.Printf("Pass: %v\n", strings.Repeat("*", len(c.Get().Pass)))
	}
}
```

It should be noted that using the `New` method with the functional options also provides the means to freely intermix
file and io.Reader inputs. The complete example can be found [here](examples/templating/value).


### Validation

The templating facilities allow also for a wide range of tests, but depend on the configuration file read. As it is
most likely user-supplied, possible consistency checks are not reliable in the form of template code.
For this purpose, *templig* also allows for the configuration structure to implement the `Validator` interface.
Implementing types provide a `Validate` method that allows *templig* to check—__after__ the configuration is
read—whether its structure should be considered valid and report errors accordingly.

```go
package main

import (
	"errors"
	"fmt"

	"github.com/AlphaOne1/templig"
)

// Config is the configuration structure
type Config struct {
	ID   int    `yaml:"id"`
	Name string `yaml:"name"`
}

// Validate fulfills the Validator interface provided by templig.
// This method is called if it is defined. It influences the outcome of the configuration reading.
func (c *Config) Validate() error {
	var result []error

	if len(c.Name) == 0 {
		result = append(result, errors.New("name is required"))
	}

	if c.ID < 0 {
		result = append(result, errors.New("id greater than zero is required"))
	}

	return errors.Join(result...)
}

// main will read and display the configuration
func main() {
	c, confErr := templig.FromFile[Config]("my_config_good.yaml")

	if confErr == nil {
		fmt.Printf("ID:   %v\n", c.Get().ID)
		fmt.Printf("Name: %v\n", c.Get().Name)
	}
}
```

Validation functionality can be as simple as in this example. But as the complexity of the configuration grows,
automated tools to generate the configuration structure and basic consistency checks could be employed. These use
e.g. JSON Schema or its embedded form in OpenAPI 2 or 3. The complete example of the simple validation above can
be found [here](examples/validate).

A non-exhaustive list of these:

* https://github.com/xeipuuv/gojsonschema (JSON Schema)
* https://github.com/atombender/go-jsonschema (JSON Schema)
* https://github.com/ogen-go/ogen (OpenAPI 3.x)
* https://github.com/go-swagger/go-swagger (OpenAPI 2.0 / Swagger 2.0)

An example combining generation and templating can be found [here](examples/configSchema).


### Output & Secret Hiding

On program start, it is advisable to output the basic parameters controlling the following execution. However, many
configurations contain secrets, credentials for databases, access tokens etc. These should normally not be printed in
plain text to any location.

*templig* offers several possibilities to write the final configuration to a `Writer`:

   1. `To` writes the configuration completely, that is including secrets, to the given `Writer`.

      ```go
      c, _ := FromFile[Config]("my_config.yaml")
      c.To(os.Stdout)
      ```

      This program will produce the following, structurally identical output to the input configuration:

      ```yaml
      id: 23
      name: Interesting Name
      passes:
        - secretPass0
        - alternativePass1
      ```

   2. `ToSecretsHidden` writes the configuration, hiding secrets recognized using the `SecretRE` regular expression.
      The example of 1. will then become:

      ```go
      c, _ := FromFile[Config]("my_config.yaml")
      c.ToSecretsHidden(os.Stdout)
      ```

      With the new output to be:

      ```yaml
      id: 23
      name: Interesting Name
      passes: '*'
      ```

   3. `ToSecretsHiddenStructured` writes the configuration, hiding secrets, but letting their structure recognizable.
      The example of 1. will then become:

      ```go
      c, _ := FromFile[Config]("my_config.yaml")
      c.ToSecretsHiddenStructured(os.Stdout)
      ```

      With the new output to be:

      ```yaml
      id: 23
      name: Interesting Name
      passes:
        - '***********'
        - '****************'
      ```

Single secrets are always replaced by a string of `*` of equal length until a length of 31. Secrets longer than 31
characters are replaced by a string of `**` followed by the number of characters and a final `**`, e.g. `**42**`.
An example usage can be found [here](examples/templating/env).

The regular expression used to identify secrets to hide can be changed globally setting `templig.SecretRE` to a
different value. It also can be set for each `Config` instance using the `SetSecretRE` method. To hide, e.g., also
identifications, one could use the following (with `SecretDefaultRE` containing the original regular expression text):

```go
c, _ := templig.FromFile[Config]("my_config.yaml")
c.SetSecretRE(regexp.MustCompile(templig.SecretDefaultRE + "|identification"))
```

### Detecting Configuration Changes

*templig* does not provide change management itself, as the configuration sources vary and are not under its control.
E.g., a network connection given to `templig.WithReader` cannot easily be read again for a comparison run. Changes can
nevertheless be detected by writing the unmodified configuration via the `To` method into a hash function and comparing
the resulting hash values. Compared to e.g. `reflect.DeepEqual`, this avoids keeping a potentially large configuration
structure in memory for a prolonged time:

```go
hasher := sha3.New384()
_ = c.To(hasher) // unmodified configuration, no secret hiding
oldHash := hasher.Sum(nil)

// ... read the configuration again into cNew ...

hasher.Reset()
_ = cNew.To(hasher)

if !bytes.Equal(oldHash, hasher.Sum(nil)) {
	slog.Info("config changed")
}
```

The complete example can be found [here](examples/configChange).
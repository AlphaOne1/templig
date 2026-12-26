<!-- SPDX-FileCopyrightText: 2026 The templig contributors.
     SPDX-License-Identifier: MPL-2.0
-->

Release Next
============

- the VEX document of releases names *templig*'s contributors as author
- the SLSA provenance of releases does not list the checksum file itself as
  subject anymore

Release 0.11.1
==============

- releases contain an OpenVEX document (`templig-vex.openvex.json`) generated
  by govulncheck, stating whether known vulnerabilities in dependencies affect
  *templig*; it is covered by the SLSA provenance of the release
- documented the scope and duration of support, the handling of secrets, the
  granting of escalated permissions and the code review requirements
- dependency updates

Release 0.11.0
==============

- __breaking:__ `MergeYAMLNodes` takes an arbitrary number of nodes
  (`MergeYAMLNodes(nodes ...*yaml.Node)`), each overlaying the previous ones
- __breaking:__ merge keys (`<<`) are resolved when merging, the result does not
  contain merge keys anymore; they are resolved with the merged content of the
  mapping they refer to and take the precedence of the source they are defined
  in, so merge keys of overlays take precedence over explicit values of earlier
  sources
- aliases refer to the merged nodes, changes of an anchored node by an overlay
  are visible through all its aliases
- __breaking:__ removed `ErrAliasNodeExpected`, it is not used anymore
- added `ErrInvalidMergeKey` for invalid merge key values, mappings merging
  themselves and merge keys not converging due to cyclic references
- anchor conflicts are detected consistently over multiple overlays, merging
  does not modify its inputs anymore and keeps the anchors in its result
- aliases in overlays referring to other anchors are no conflict anymore,
  `null` replaces and is replaced by nodes regardless of their anchors
- all mapping keys equal to an overlay key are overwritten, e.g. both `1` and
  `0x1`, instead of only the first one
- sequences and mappings tagged with `!replace` replace the nodes they overlay,
  regardless of their kind, instead of being merged with them; the tag is
  removed from the result, on other nodes it is reported as
  `ErrInvalidReplaceTag`
- added an example for overlays with merge keys and the `!replace` tag
- single sources are processed like multiple ones, so merge keys and replace
  tags are handled the same way
- decoding errors of the merged configuration are reported as
  `could not decode configuration`
- dependency updates

Release 0.10.3
==============

- empty configuration sources are skipped when overlaying, instead of failing;
  if all sources are empty, an error is still reported
- `null` values can be overwritten by and overwrite values of any kind when
  merging
- mapping keys are compared by type and value when merging, e.g. `1` and `0x1`
  are the same key, `1` and `"1"` are not; aliases used as keys are resolved
- aliases are resolved before checking for kind mismatches when merging, aliases
  without target are reported as error instead of causing a panic
- dependency updates

Release 0.10.2
==============

- integrated SBOM generation
- added an example for how to watch for changes in configuration inputs
- changed to self-maintained GoReportCard
- fixed `ToSecretsHidden` and `ToSecretsHiddenStructured` ignoring custom
  `MarshalYAML` methods with pointer receivers.
- `ToFile` creates new files with permissions `0600` and reports errors on
  `Close`
- `read` template function reports errors other than non-existing files
- updated documentation
- dependency updates

Release 0.10.1
==============

- updated the minimum Go version to 1.26
- dependency updates

Release 0.10.0
==============

- added functional options for construction
- added `WithValue` option that generates values accessible
  via `.Values.valName` inside of configuration templates
- dependency updates

Release 0.9.4
=============

- added `token` to secret detection
- dependency updates

Release 0.9.3
=============

- added a common initialization function for the Config type
- added Test that Config-local regexp object is initialized
- added documentation for architecture
- added security assurance case
- added roadmap
- added documentation for SLSA provenance verification
- harden GitHub actions against injections via {{...}}
- dependency updates

Release 0.9.2
=============

- added go fix for deprecated function `FromFiles`

Release 0.9.1
=============

- dependency updates
- remove invalid secretRE update on config overlays
- restored complete test coverage

Release 0.9.0
=============

- introduced `Config.SetSecretRE` to allow users to define their own secret regex
  per instance
- extended `HideSecrets` to now need a regex to match secrets, the old behavior
  can be achieved as follows:

  ```go
  func HideSecretsOld(node *yaml.Node, hideStructure bool) {
      HideSecrets(node, hideStructure, regexp.MustCompile(templig.SecretDefaultRE))
  }
  ```

  As we did not yet reach version 1.0, this breaking change is acceptable. Note that
  from version 1.0 on, this would not be accepted.
- dependency updates

Release 0.8.4
=============

- introduced a governance model
- enforce DCO
- REUSE compliance
- dependency updates

Release 0.8.3
=============

- changed unmaintained gopkg.in/yaml.v3 to go.yaml.in/yaml/v4
- dependency updates

Release 0.8.2
=============

- documentation clarification for `Config.Get`
- dependency updates
- redacted code using AI to point out potential

Release 0.8.1
=============

- configured linter
- adhered to linter comments

Release 0.8.0
=============

- add an example for config object generation from JSON schema
- more documentation in examples
- updated dependencies
- add `golangci-lint` checks

Release 0.7.0
=============

- give user the possibility to disallow additional templig template functions or add their own ones

Release 0.6.2
=============

- update x/crypto dependency 0.34.0 → 0.35.0

Release 0.6.1
=============

- fix not printing using secret hiding
- documentation for configuration printing and secret hiding
- extended templating/env example to print the configuration hiding its secrets
- improve the secret detection mechanism

Release 0.6.0
=============

- deprecated `FromFiles`, replaced by `FromFile`
- multi-reader support for `From`
- multi-file support for `FromFile`

Release 0.5.0
=============

- added `arg` and `hasArg` template functions
- documentation structure improved
- restructured examples to specifically address templating functions

Release 0.4.1
=============

- added documentation for `FromFiles`

Release 0.4.0
=============

- use parse structure of YAML documents for secret hiding
- documentation fixes
- node-based function `HideSecrets`, to hide secret in configurations

Release 0.3.0
=============

- dependency updates
- added node-based YAML merge function `MergeYAMLNodes` to prevent
  deserialization inaccuracies
- added `FromFiles` to facilitate reading from multiple input files
  that overlay each other in order

Release 0.2.0
=============

- added `read` function to read file contents
- added `Validator` interface so that configurations can
  be checked for validity when they are being loaded

Release 0.1.0
=============

Initial release

- added base config reader
- added support to use text/template
- added sprig functions for templates

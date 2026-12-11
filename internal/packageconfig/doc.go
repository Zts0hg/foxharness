/*
Package packageconfig parses scenario-package manifests, checks fixed release
compatibility and validates declared resources through an opened filesystem root.
It uses the public agent contract for entry options and the host API version.
Validation performs no source acquisition, executable lookup or worker execution.
Schema declarations retain their raw JSON. CompileSchema checks the supported
Draft 2020-12 contract with trusted offline meta-schemas, disables external
references and returns an immutable validator for bounded JSON arguments.
Numbers follow encoding/json float64 and the pinned library's semantics; formats
and content annotations are not asserted, and defaults never rewrite arguments.
*/
package packageconfig

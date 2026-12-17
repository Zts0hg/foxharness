/*
Package extension helps independently built workers register and serve Vulpine
scenarios and tools over bounded JSON-RPC 2.0 lines. Serve owns its protocol
streams; application logs belong on stderr. Workflow Core capabilities are
invocation-bound. Tool handlers receive no capability to start a parent run.
The host validates manifests, schemas, compatibility and execution permissions.
*/
package extension

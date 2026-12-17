/*
Package agent defines the public contracts for embedding Vulpine and invoking
scenario packages. It owns its values and depends only on the standard library.

The vulpine package supplies the default implementation. These contracts do not
expose a replaceable agent loop, provider implementation, storage adapter or
runtime profile. Config is process-local host configuration, not a worker wire
message; credentials and callbacks must not be forwarded to workers.

Hosts provide defensive copies of returned catalogs, results and event payloads.
Observers receive owned observations, not mutable runtime state, and must return
promptly. Run and InvokeScenario reject same-session reentry while busy; Cancel
remains callable from observers and tools. Tool callbacks do not acquire the
workflow capability to start another run on their active parent session.

Close stops admissions and signals cancellation before returning retryable busy
when work remains active. After receiving the operation result, callers retry
Close to drain owned work, recover finish persistence and release resources. A
recovery failure retains the state needed for retry. Successful close is
idempotent; completing a run does not close its reusable session.
*/
package agent

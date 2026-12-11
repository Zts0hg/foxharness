/*
Package extensionproc owns one package worker process tree and its bounded
bidirectional protocol. Core execution authority is injected by the host; this
package never constructs runtime mechanisms or restarts a failed worker.
*/
package extensionproc

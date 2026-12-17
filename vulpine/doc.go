/*
Package vulpine constructs the default reusable Vulpine host. Public configuration,
sessions, results, permissions and tools are defined in package agent. Hosts
and sessions must be closed explicitly; ordinary run completion keeps them
available. Independently installed packages activate when a host is created.
*/
package vulpine

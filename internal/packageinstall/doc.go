/*
Package packageinstall acquires immutable scenario-package content and manages
explicit-scope selections. Source directories remain developer-owned; only
opened staging/cache authorities permit mutation. Workers are probed through a
consumer-owned port without granting core execution during installation.
*/
package packageinstall

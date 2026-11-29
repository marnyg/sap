// Package boot is the shared start of the sap binaries — actors/cmd's
// and any application's built on sap (the agent module's, ADR-0013):
// log shape, key persistence (-state, -print-id), the iroh bind and
// the actor over it, and actor-id flags. It binds iroh, so everything
// but this file and ids.go sits behind build tag `iroh`, like the
// binaries that use it: an untagged build of actors/ stays C-free.
// Public, not cmd/internal, because Go forbids importing internal/
// across modules.
package boot

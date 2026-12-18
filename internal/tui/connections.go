package tui

import "context"

/* ConnectionRequest carries a transient dialog submission. Secret is input-only. */
type ConnectionRequest struct {
	Action, Provider, Preset, Account, Model, Protocol, Endpoint, Secret string
	KeyRef                                                               string
	// SignIn records the explicit choice to authorize a signed-out registration.
	SignIn   bool
	Snapshot [32]byte
}

/* CreatesAccountProfile identifies a catalog choice that saves a new profile for a login. */
func (r ConnectionRequest) CreatesAccountProfile() bool {
	return (r.Action == "register" || r.Action == "choose") && r.Account != "" && r.Provider == ""
}

/* ConnectionOption is a selectable public description and its next action. */
type ConnectionOption struct {
	Label   string
	Current bool
	Request ConnectionRequest
}

/* ConnectionResult carries only display data back to the terminal. */
type ConnectionResult struct {
	DefaultSnapshot                                              [32]byte
	Options                                                      []ConnectionOption
	Message, Provider, Profile, Model, Protocol, Account, Effort string
	Changed, OfferDefault                                        bool
}

/* ConnectionAction performs cancellable operations outside the editor. */
type ConnectionAction func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error)

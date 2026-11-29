// Package fcswitch says whether the connection to a fulfilment centre is on: «Внешний API», the exchange and the
// hand-overs. It is switched off and hidden in every release since Plan 8a (the maintainer, 2026-11-29: «just disabled and
// hidden from the user»); a build for development and tests switches it on only when the wyo server was started with
// the start flag --test-fulfilment-centre, for the connection's own tests. Nothing else decides it.
package fcswitch

import "github.com/prankyman/wyo/internal/buildinfo"

// On says whether the connection is on, given the start flag --test-fulfilment-centre. In a release build it is false
// whatever the flag says: buildinfo.TestBuild is the constant false there, so the flag is never even looked at.
func On(startFlag bool) bool {
	return buildinfo.TestBuild && startFlag
}

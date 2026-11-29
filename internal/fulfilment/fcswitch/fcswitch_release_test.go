//go:build !wyotest

package fcswitch_test

import (
	"testing"

	"github.com/prankyman/wyo/internal/fulfilment/fcswitch"
)

// A released wyo server never switches the connection on: the start flag, whatever it says, changes nothing.
func TestTheConnectionToAFulfilmentCentreIsOffInEveryReleaseBuild(t *testing.T) {
	t.Parallel()

	for _, flag := range []bool{false, true} {
		if fcswitch.On(flag) {
			t.Errorf("a release build with the start flag %v: the connection is on", flag)
		}
	}
}

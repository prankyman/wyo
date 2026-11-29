//go:build wyotest

package fcswitch_test

import (
	"testing"

	"github.com/prankyman/wyo/internal/fulfilment/fcswitch"
)

// A build for development and tests switches the connection on only when the wyo server was started with the start flag.
func TestATestBuildSwitchesTheConnectionOnOnlyByItsStartFlag(t *testing.T) {
	t.Parallel()

	for _, flag := range []bool{false, true} {
		if got := fcswitch.On(flag); got != flag {
			t.Errorf("a test build with the start flag %v: the connection is on %v", flag, got)
		}
	}
}

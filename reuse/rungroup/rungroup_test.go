package rungroup

import (
	"time"

	"testing"
)

const (
	testDelaySeconds = 3
)

func TestRunGroup(t *testing.T) {

	g := Group{}

	// for the moment the test just confirms rungroup function signatures
	g.Run(func() error { return nil }, DelayQuit(testDelaySeconds*time.Second))
}

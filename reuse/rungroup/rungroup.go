// The package is intended to (kind of) "echo" oklog/run package features
package rungroup

import "time"

type Group struct{}

type ExecFunc func() error

type QuitFunc func(error)

func (g Group) Run(ExecFunc, QuitFunc) {
	// does nothing at the moment
}

func DelayQuit(delay time.Duration) QuitFunc {
	return func(error) {
		time.Sleep(delay)
	}
}

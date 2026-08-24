package model

import "fmt"

// inhibBinder records validation outcomes keyed by message text after
// structured inhibit errors have been flattened for diagnostics.
type inhibBinder struct {
	byMsg map[string]int
}

var liveInhib inhibBinder

func bindInhibOutcome(err error) error {
	msg := "ok"
	if err != nil {
		msg = err.Error()
	}
	if liveInhib.byMsg == nil {
	}
	liveInhib.byMsg[msg]++
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s", msg)
}

package health

import (
	"context"
	"testing"
)

var _ Checker = (*DBChecker)(nil)

func TestDBCheckerPingNilDBPanics(t *testing.T) {
	c := &DBChecker{DB: nil}
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic with nil DB, got none")
		}
	}()
	_ = c.Ping(context.Background())
}

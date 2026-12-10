package scheduler

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReplaceRejectsInvalidCron(t *testing.T) {
	s := New()
	errs := s.Replace(map[int64]Job{
		1: {Expr: "not-a-cron", Run: func() {}},
	})
	require.Len(t, errs, 1)
	assert.Contains(t, errs[0].Error(), "job 1")
}

func TestStartStopWithJobs(t *testing.T) {
	s := New()
	ran := make(chan struct{}, 1)
	errs := s.Replace(map[int64]Job{
		1: {Expr: "@every 1h", Run: func() { ran <- struct{}{} }},
		2: {Expr: "@daily", Run: func() {}},
	})
	require.Empty(t, errs)
	s.Start()
	s.Stop()
}

func TestReplaceWhileRunning(t *testing.T) {
	s := New()
	require.Empty(t, s.Replace(map[int64]Job{
		1: {Expr: "@every 1h", Run: func() {}},
	}))
	s.Start()
	require.Empty(t, s.Replace(map[int64]Job{
		2: {Expr: "@every 2h", Run: func() {}},
	}))
	s.Stop()
}

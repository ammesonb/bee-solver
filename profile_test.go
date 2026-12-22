package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTimer(t *testing.T) {
	assert.Equal(t, time.Time{}, started[phaseLoad])

	t.Cleanup(func() {
		started[phaseLoad] = time.Time{}
		elapsed[phaseLoad] = time.Duration(0)
	})

	assert.ErrorContains(t, stop(phaseLoad), "Timer was never started")
	then := time.Now()
	start(phaseLoad)
	assert.Greater(t, started[phaseLoad], then)
	stop(phaseLoad)
	assert.Greater(t, elapsed[phaseLoad].Nanoseconds(), int64(0))
}

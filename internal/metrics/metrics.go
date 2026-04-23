package metrics

import (
	"expvar"
	"sync/atomic"
)

// atomic makes those 3 steps into one uninterruptible operation at the CPU level.
//
//	No other goroutine can sneak in between read and write:
type JobMetrics struct {
	JobsProcessed atomic.Int64
	JobsFailed    atomic.Int64
	JobsCreated   atomic.Int64
}

var Global = &JobMetrics{}

func init() {
	// Package expvar provides a standardized interface to public variables, such as operation counters in servers.
	//  It exposes these variables via HTTP at /debug/vars in JSON format
	expvar.Publish("jobs_processed", expvar.Func(func() any {
		return Global.JobsProcessed.Load()
	}))
	expvar.Publish("jobs_failed", expvar.Func(func() any {
		return Global.JobsFailed.Load()
	}))
	expvar.Publish("jobs_created", expvar.Func(func() any {
		return Global.JobsCreated.Load()
	}))
}

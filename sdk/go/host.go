package datasnoop

import (
	"context"
	"errors"

	"go.opentelemetry.io/otel/metric"
)

type hostReading struct {
	name, unit string
	value      float64
}

// register observes the sampler on every collection of the meter.
func (sampler *hostSampler) register(meter metric.Meter) error {
	// Priming gives the first collection a CPU interval to measure.
	sampler.sample()
	gauges := map[string]metric.Float64ObservableGauge{}
	instruments := []metric.Observable{}
	var failures []error
	for name, unit := range map[string]string{
		"system.cpu.utilization":        "1",
		"system.memory.utilization":     "1",
		"system.memory.usage":           "By",
		"system.filesystem.utilization": "1",
	} {
		gauge, err := meter.Float64ObservableGauge(name, metric.WithUnit(unit))
		failures = append(failures, err)
		gauges[name] = gauge
		instruments = append(instruments, gauge)
	}
	_, err := meter.RegisterCallback(func(_ context.Context, observer metric.Observer) error {
		for _, reading := range sampler.sample() {
			observer.ObserveFloat64(gauges[reading.name], reading.value)
		}
		return nil
	}, instruments...)
	return errors.Join(append(failures, err)...)
}

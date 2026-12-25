//go:build !linux

package datasnoop

// hostSampler reports nothing where host resources cannot be read.
type hostSampler struct{}

func newHostSampler() *hostSampler { return &hostSampler{} }

func (*hostSampler) sample() []hostReading { return nil }

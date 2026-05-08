package main

import (
	"time"

	"github.com/mengelbart/mrtp"
	"github.com/mengelbart/mrtp/cmdmain"
	"github.com/mengelbart/mrtp/subcmd"
)

var _ mrtp.BWE = (*customBWE)(nil)

type customBWE struct{}

// OnAck implements [mrtp.BWE].
func (c *customBWE) OnAck(sequenceNumber uint64, size int, departure time.Time, arrival time.Time, ecn mrtp.ECN) {
}

// OnLoss implements [mrtp.BWE].
func (c *customBWE) OnLoss(sequenceNumber uint64, size int, departure time.Time) {
}

// UpdateECNCounts implements [mrtp.BWE].
func (c *customBWE) UpdateECNCounts(ect0 uint64, ect1 uint64, ce uint64) {
}

// UpdateRTT implements [mrtp.BWE].
func (c *customBWE) UpdateRTT(rtt time.Duration) {
}

// UpdateTargetRate implements [mrtp.BWE].
func (c *customBWE) UpdateTargetRate(time.Time) int {
	return 500_000
}

func init() {
	subcmd.BWEFactories["custom"] = subcmd.BWEFactoryFunc(func(subcmd.BWEConfig) (mrtp.BWE, error) {
		return &customBWE{}, nil
	})
}

func main() {
	cmdmain.Main()
}

package autoclaim

import (
	"testing"

	"github.com/0xPolygon/zkevm-bridge-service/bridgectrl/pb"
	"github.com/stretchr/testify/assert"
)

func TestFilterBySourceNetwork(t *testing.T) {
	bridges := []*pb.Deposit{
		{DepositCnt: 13, NetworkId: 76}, // ours
		{DepositCnt: 23, NetworkId: 44}, // another rollup
		{DepositCnt: 23, NetworkId: 76}, // ours
		{DepositCnt: 7, NetworkId: 0},   // L1 origin
	}

	t.Run("unset claims every source network", func(t *testing.T) {
		ac := autoclaim{cfg: &Config{}}
		got := ac.filterBySourceNetwork(bridges)
		assert.Equal(t, 4, len(got))
	})

	t.Run("set restricts to the configured source network", func(t *testing.T) {
		src := uint32(76)
		ac := autoclaim{cfg: &Config{SourceNetworkID: &src}}
		got := ac.filterBySourceNetwork(bridges)
		assert.Equal(t, 2, len(got))
		for _, b := range got {
			assert.Equal(t, uint32(76), b.NetworkId)
		}
	})

	t.Run("set to a network with no bridges yields none", func(t *testing.T) {
		src := uint32(99)
		ac := autoclaim{cfg: &Config{SourceNetworkID: &src}}
		got := ac.filterBySourceNetwork(bridges)
		assert.Equal(t, 0, len(got))
	})
}

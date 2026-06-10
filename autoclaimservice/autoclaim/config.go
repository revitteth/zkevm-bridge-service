package autoclaim

import (
	"github.com/0xPolygon/zkevm-bridge-service/config/types"
	"github.com/ethereum/go-ethereum/common"
)

// Config represents the configuration of the AutoClaim package
type Config struct {
	// AuthorizedClaimMessageAddresses are the allowed address to bridge message with autoClaim
	AuthorizedClaimMessageAddresses []common.Address `mapstructure:"AuthorizedClaimMessageAddresses"`
	// AutoClaimInterval is time between each iteration
	AutoClaimInterval types.Duration `mapstructure:"AutoClaimInterval"`
	// MaxNumberOfClaimsPerGroup is the maximum number of claims per group. 0 means group claims is disabled
	MaxNumberOfClaimsPerGroup int `mapstructure:"MaxNumberOfClaimsPerGroup"`
	// BridgeURL is the URL of the bridge service
	BridgeURL string `mapstructure:"BridgeURL"`
	// SourceNetworkID, when set, restricts auto-claiming to bridges that originate from this
	// network only (matched against each deposit's origin network_id). When unset, bridges
	// from every source network are claimed (the previous behaviour).
	//
	// On a shared AggLayer rollup manager many rollups settle their L2->L1 exits on the same
	// L1, so the claimer would otherwise sponsor (pay gas for) every co-tenant's exits. Set
	// this to our own rollup's network id (e.g. Miden) so we only sponsor our own bridges.
	SourceNetworkID *uint32 `mapstructure:"SourceNetworkID"`
}

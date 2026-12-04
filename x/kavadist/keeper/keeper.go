// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package keeper

import "github.com/kava-labs/kava/x/kavadist/types"

// Keeper handles community pool multi-spend proposals.
type Keeper struct {
	distKeeper       types.DistKeeper
	blacklistedAddrs map[string]bool
}

func NewKeeper(dk types.DistKeeper, blacklistedAddrs map[string]bool) Keeper {
	return Keeper{
		distKeeper:       dk,
		blacklistedAddrs: blacklistedAddrs,
	}
}

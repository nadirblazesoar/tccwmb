// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// BankKeeper defines the expected bank keeper (noalias)
type BankKeeper interface {
	GetSupply(ctx sdk.Context, denom string) sdk.Coin
}

// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
package types

import errorsmod "cosmossdk.io/errors"

var ErrInvalidParams = errorsmod.Register(ModuleName, 1, "invalid params")

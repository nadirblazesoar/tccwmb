// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package rest

import (
	"github.com/gorilla/mux"

	"github.com/cosmos/cosmos-sdk/client"
)

// RegisterRoutes registers kavadist-related REST handlers to a router
func RegisterRoutes(cliCtx client.Context, rtr *mux.Router) {
	registerQueryRoutes(cliCtx, rtr)
}

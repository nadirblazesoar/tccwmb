// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
package types

// Events for the module
const (
	AttributeValueCategory = ModuleName

	// Event Types
	EventTypeConvertERC20ToCoin = "convert_evm_erc20_to_coin"
	EventTypeConvertCoinToERC20 = "convert_evm_erc20_from_coin"

	EventTypeConvertCosmosCoinToERC20   = "convert_cosmos_coin_to_erc20"
	EventTypeConvertCosmosCoinFromERC20 = "convert_cosmos_coin_from_erc20"

	// Event Attributes - Common
	AttributeKeyReceiver = "receiver"
	AttributeKeyAmount   = "amount"

	// Event Attributes - Conversions
	AttributeKeyInitiator    = "initiator"
	AttributeKeyERC20Address = "erc20_address"
)

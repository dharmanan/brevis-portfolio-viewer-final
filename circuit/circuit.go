package main

import (
	"github.com/brevis-network/brevis-sdk/sdk"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

type AppCircuit struct {
	UserAddr sdk.Uint248
}

type AppCircuitWitness struct {
	TxHash common.Hash
}


var EventIdSwap = sdk.ParseEventID(
	hexutil.MustDecode("0xc42079f94a6350d7e6235f29174924f928cc2ac818eb64fed8004e115fbcca67"))
var EventIdTransfer = sdk.ParseEventID(
	hexutil.MustDecode("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"))

var RouterAddress = sdk.ConstUint248(
	common.HexToAddress("0xEf1c6E67703c7BD7107eed8303Fbe6EC2554BF6B"))


var UsdcPoolAddress = sdk.ConstUint248(
	common.HexToAddress("0x88e6a0c2ddd26feeb64f039a2c41296fcb3f5640"))
var UsdcAddress = sdk.ConstUint248(
	common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"))
var Salt = sdk.ConstFromBigEndianBytes(
	hexutil.MustDecode("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"))

func (c *AppCircuit) Allocate() (maxReceipts, maxSlots, maxTransactions int) {
	return 32, 0, 0
}

func (c *AppCircuit) Define(api *sdk.CircuitAPI, in sdk.DataInput) error {
	u248 := api.Uint248

	receipts := sdk.NewDataStream(api, in.Receipts)
    
	sdk.AssertEach(receipts, func(l sdk.Receipt) sdk.Uint248 {
		recipientIsRouter := u248.IsEqual(api.ToUint248(l.Fields[1].Value), RouterAddress)
		userAddr := u248.Select(
			recipientIsRouter, api.ToUint248(l.Fields[2].Value), api.ToUint248(l.Fields[1].Value))
		assertionPassed := u248.And(
			u248.IsEqual(userAddr, c.UserAddr),
			u248.IsEqual(l.Fields[0].Contract, UsdcPoolAddress),
			u248.IsEqual(l.Fields[1].Contract, UsdcPoolAddress),
			u248.IsEqual(l.Fields[2].Contract, UsdcAddress),
			u248.IsEqual(l.Fields[0].EventID, api.ToUint248(EventIdSwap)),
			u248.IsEqual(l.Fields[1].EventID, api.ToUint248(EventIdSwap)),
			u248.IsEqual(l.Fields[2].EventID, api.ToUint248(EventIdTransfer)),
			u248.IsZero(l.Fields[0].IsTopic),                     // `amount0` is not a topic field
			u248.IsEqual(l.Fields[0].Index, sdk.ConstUint248(0)), // `amount0` is the 0th data field in the `Swap` event
			l.Fields[1].IsTopic,                                  // `recipient` is a topic field
			u248.IsEqual(l.Fields[1].Index, sdk.ConstUint248(2)), // `recipient` is the 2nd topic field in the `Swap` event
			l.Fields[2].IsTopic,                                  // `from` is a topic field
			u248.IsEqual(l.Fields[2].Index, sdk.ConstUint248(1)), // `from` is the 1st index field in the `Transfer` event
		)
		return assertionPassed
	})
	blockNums := sdk.Map(receipts, func(cur sdk.Receipt) sdk.Uint248 { return api.ToUint248(cur.BlockNum) })
	volumes := sdk.Map(receipts, func(cur sdk.Receipt) sdk.Uint248 {
		valInt := api.ToInt248(cur.Fields[0].Value)
		return api.Int248.ABS(valInt)
	})
	minBlockNum := sdk.Min(blockNums)
	sumVolume := sdk.Sum(volumes)
	api.OutputBytes32(Salt)
	api.OutputUint(248, sumVolume)
	api.OutputUint(64, minBlockNum)
	api.OutputAddress(c.UserAddr)
	return nil
}

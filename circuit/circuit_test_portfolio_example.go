package main

import (
    "os"
    "testing"
    "math/big"
    "github.com/brevis-network/brevis-sdk/test"
    "github.com/brevis-network/brevis-sdk/sdk"
    "github.com/ethereum/go-ethereum/common"
)

func init() {

}

func TestAppCircuit(t *testing.T) {
    rpc := os.Getenv("ETH_RPC_URL")
    outDir := "/tmp/circuitOut"
    app, err := sdk.NewBrevisApp(1, rpc, outDir)
    if err != nil {
        t.Fatalf("BrevisApp init error: %v", err)
    }

    app.AddReceipt(sdk.ReceiptData{
        TxHash:   common.HexToHash("0x43f6722e578a6ed6ed9f2c30a430d0242b8e778f00390ed91c8cce176d258a84"),
        BlockNum: big.NewInt(18446788),
        Fields: []sdk.LogFieldData{
            
            {
                Contract:   common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"),
                EventID:    common.HexToHash("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"),
                LogPos:     2,
                IsTopic:    true,
                FieldIndex: 1,
                Value:      common.HexToHash("0x0000000000000000000000007e5f4552091a6916e5d764e2a9b5c8b2f2e3c2b6"),
            },
            
            {
                Contract:   common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"),
                EventID:    common.HexToHash("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"),
                LogPos:     2,
                IsTopic:    true,
                FieldIndex: 2,
                Value:      common.HexToHash("0x000000000000000000000000e592427a0aece92de3edee1f18e0157c05861564"),
            },
            
            {
                Contract:   common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"),
                EventID:    common.HexToHash("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"),
                LogPos:     2,
                IsTopic:    false,
                FieldIndex: 0,
                Value:      common.HexToHash("0x0000000000000000000000000000000000000000000000000000000005f5e100"),
            },
            
            {
                Contract:   common.HexToAddress("0x88e6a0c2ddd26feeb64f039a2c41296fcb3f5640"),
                EventID:    common.HexToHash("0xc42079f94a6350d7e6235f29174924f928cc2ac818eb64fed8004e115fbcca67"),
                LogPos:     3,
                IsTopic:    false,
                FieldIndex: 0,
                Value:      common.HexToHash("0x0000000000000000000000000000000000000000000000000000000005f5e100"),
            },
            
            {
                Contract:   common.HexToAddress("0x88e6a0c2ddd26feeb64f039a2c41296fcb3f5640"),
                EventID:    common.HexToHash("0xc42079f94a6350d7e6235f29174924f928cc2ac818eb64fed8004e115fbcca67"),
                LogPos:     3,
                IsTopic:    true,
                FieldIndex: 1,
                Value:      common.HexToHash("0x0000000000000000000000007e5f4552091a6916e5d764e2a9b5c8b2f2e3c2b6"),
            },
        },
    })

    appCircuit := &AppCircuit{
        UserAddr: sdk.ConstUint248(common.HexToAddress("0x7e5f4552091a6916e5d764e2a9b5c8b2f2e3c2b6")),
    }
    appCircuitAssignment := &AppCircuit{
        UserAddr: sdk.ConstUint248(common.HexToAddress("0x7e5f4552091a6916e5d764e2a9b5c8b2f2e3c2b6")),
    }

    in, err := app.BuildCircuitInput(appCircuitAssignment)
    if err != nil {
        t.Fatalf("BuildCircuitInput error: %v", err)
    }

    test.ProverSucceeded(t, appCircuit, appCircuitAssignment, in)
}

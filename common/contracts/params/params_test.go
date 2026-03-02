package params

import (
	"testing"

	meshthor "github.com/vechain/mesh/thor"
	"github.com/vechain/thor/v2/thor"
)

func TestNewParamsContract(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, err := NewParamsContract("0x0000000000000000000000000000506172616d73", mockClient)
	if err != nil {
		t.Fatalf("Failed to create ParamsContract: %v", err)
	}
	if contract.address != "0x0000000000000000000000000000506172616d73" {
		t.Errorf("Expected address %s, got %s", "0x0000000000000000000000000000506172616d73", contract.address)
	}
}

func TestParamsContract_Get(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewParamsContract("0x0000000000000000000000000000506172616d73", mockClient)

	// Mock the contract call result for key "delegator-contract-address"
	mockClient.SetMockCallResultWithCall("0x0000000000000000000000000000506172616d73", "", "0x8eaa6ac000000000000064656c656761746f722d636f6e74726163742d61646472657373", "0x00000000000000000000000003c557be98123fdb6fad325328ac6eb77de7248c")

	result, err := contract.Get("delegator-contract-address")
	if err != nil {
		t.Fatalf("Get() returned error: %v", err)
	}

	expected := thor.MustParseAddress("0x03C557bE98123fdb6faD325328AC6eB77de7248C")
	stargateAddr := thor.BytesToAddress(result.Bytes())
	if stargateAddr != expected {
		t.Errorf("Expected %s, got %s", expected.String(), stargateAddr.String())
	}
}

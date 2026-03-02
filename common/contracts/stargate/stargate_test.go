package stargate

import (
	"math/big"
	"testing"

	"github.com/vechain/mesh/thor"
)

func TestNewStargateContract(t *testing.T) {
	mockClient := thor.NewMockVeChainClient()

	contract, err := NewStargateContract("0x03C557bE98123fdb6faD325328AC6eB77de7248C", mockClient)
	if err != nil {
		t.Errorf("NewStargateContract() error = %v, want nil", err)
	}

	if contract == nil || contract.address != "0x03C557bE98123fdb6faD325328AC6eB77de7248C" {
		t.Errorf("NewStargateContract() address = %v, want 0x03C557bE98123fdb6faD325328AC6eB77de7248C", contract.address)
	}
}

func TestStargateContract_GetStargateNFTContract(t *testing.T) {
	mockClient := thor.NewMockVeChainClient()
	contract, _ := NewStargateContract("0x03C557bE98123fdb6faD325328AC6eB77de7248C", mockClient)

	// Test successful call - return properly encoded ABI address
	mockClient.SetMockCallResultWithCall("0x03C557bE98123fdb6faD325328AC6eB77de7248C", "", "0xcf08a71c", "0x0000000000000000000000001856c533ac2d94340aaa8544d35a5c1d4a21dee7")

	stargateNFTAddr, err := contract.GetStargateNFTContract()
	if err != nil {
		t.Errorf("GetStargateNFTContract() error = %v, want nil", err)
	}

	expectedAddr := "0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7"
	if stargateNFTAddr.String() != expectedAddr {
		t.Errorf("GetStargateNFTContract() = %v, want %v", stargateNFTAddr.String(), expectedAddr)
	}
}

func TestStargateContract_ClaimableRewardsByTokenID(t *testing.T) {
	mockClient := thor.NewMockVeChainClient()
	contract, _ := NewStargateContract("0x03C557bE98123fdb6faD325328AC6eB77de7248C", mockClient)

	// Test successful call - return properly encoded ABI uint256
	mockClient.SetMockCallResultWithCall("0x03C557bE98123fdb6faD325328AC6eB77de7248C", "", "0x9835fc7e0000000000000000000000000000000000000000000000000000000000000001", "0x00000000000000000000000000000000000000000000000000000000000f4240") // 1000000 in hex

	tokenID := big.NewInt(1)
	claimableRewards, err := contract.ClaimableRewardsByTokenID(tokenID)
	if err != nil {
		t.Errorf("ClaimableRewardsByTokenID() error = %v, want nil", err)
	}

	expectedRewards := big.NewInt(1000000)
	if claimableRewards.Cmp(expectedRewards) != 0 {
		t.Errorf("ClaimableRewardsByTokenID() = %v, want %v", claimableRewards, expectedRewards)
	}
}

func TestStargateContract_LockedRewardsByTokenID(t *testing.T) {
	mockClient := thor.NewMockVeChainClient()
	contract, _ := NewStargateContract("0x03C557bE98123fdb6faD325328AC6eB77de7248C", mockClient)

	// Test successful call - return properly encoded ABI uint256
	mockClient.SetMockCallResultWithCall("0x03C557bE98123fdb6faD325328AC6eB77de7248C", "", "0xc728b7400000000000000000000000000000000000000000000000000000000000000001", "0x0000000000000000000000000000000000000000000000000000000000053020") // 340000 in hex

	tokenID := big.NewInt(1)
	lockedRewards, err := contract.LockedRewardsByTokenID(tokenID)
	if err != nil {
		t.Errorf("LockedRewardsByTokenID() error = %v, want nil", err)
	}

	expectedRewards := big.NewInt(340000)
	if lockedRewards.Cmp(expectedRewards) != 0 {
		t.Errorf("LockedRewardsByTokenID() = %v, want %v", lockedRewards, expectedRewards)
	}
}

package stargate

import (
	"math/big"
	"testing"

	meshtests "github.com/vechain/mesh/tests"
	"github.com/vechain/mesh/thor"
)

func TestNewStargateNFTContr(t *testing.T) {
	mockClient := thor.NewMockVeChainClient()

	contract, err := NewStargateNFTContract("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", mockClient)
	if err != nil {
		t.Errorf("NewStargateNFTContract() error = %v, want nil", err)
	}

	if contract == nil || contract.address != "0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7" {
		t.Errorf("NewStargateNFTContract() address = %v, want 0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", contract.address)
	}
}

func TestStargateNFTContract_OwnerTotalVetStaked(t *testing.T) {
	mockClient := thor.NewMockVeChainClient()
	contract, _ := NewStargateNFTContract("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", mockClient)

	// Test successful call - return properly encoded ABI uint256
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "", "0xa780f539000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa", "0x0000000000000000000000000000000000000000000000000000000005f5e100")     // 100000000 in hex
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "1000", "0xa780f539000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa", "0x0000000000000000000000000000000000000000000000000000000000000000") // 0 in hex

	totalVetStaked, err := contract.OwnerTotalVetStaked(meshtests.FirstSoloAddress, "")
	if err != nil {
		t.Errorf("OwnerTotalVetStaked() error = %v, want nil", err)
	}

	expectedStaked := big.NewInt(100000000)
	if totalVetStaked.Cmp(expectedStaked) != 0 {
		t.Errorf("OwnerTotalVetStaked() = %v, want %v", totalVetStaked, expectedStaked)
	}

	totalVetStaked, err = contract.OwnerTotalVetStaked(meshtests.FirstSoloAddress, "1000")
	if err != nil {
		t.Errorf("OwnerTotalVetStaked() error = %v, want nil", err)
	}

	expectedStaked = big.NewInt(0)
	if totalVetStaked.Cmp(expectedStaked) != 0 {
		t.Errorf("OwnerTotalVetStaked() = %v, want %v", totalVetStaked, expectedStaked)
	}
}

func TestStargateNFTContract_BalanceOf(t *testing.T) {
	mockClient := thor.NewMockVeChainClient()
	contract, _ := NewStargateNFTContract("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", mockClient)

	// Test successful call - return properly encoded ABI uint256
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "", "0x70a08231000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa", "0x0000000000000000000000000000000000000000000000000000000000000000")     // 50 in hex
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "1000", "0x70a08231000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa", "0x0000000000000000000000000000000000000000000000000000000000000005") // 20 in hex

	balance, err := contract.BalanceOf(meshtests.FirstSoloAddress, "")
	if err != nil {
		t.Errorf("BalanceOf() error = %v, want nil", err)
	}

	expectedBalance := big.NewInt(0)
	if balance.Cmp(expectedBalance) != 0 {
		t.Errorf("BalanceOf() = %v, want %v", balance, expectedBalance)
	}

	balance, err = contract.BalanceOf(meshtests.FirstSoloAddress, "1000")
	if err != nil {
		t.Errorf("BalanceOf() error = %v, want nil", err)
	}

	expectedBalance = big.NewInt(5)
	if balance.Cmp(expectedBalance) != 0 {
		t.Errorf("BalanceOf() = %v, want %v", balance, expectedBalance)
	}
}

func TestStargateNFTContract_TokenOfOwnerByIndex(t *testing.T) {
	mockClient := thor.NewMockVeChainClient()
	contract, _ := NewStargateNFTContract("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", mockClient)

	// Test successful call - return properly encoded ABI uint256
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "", "0x2f745c59000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa0000000000000000000000000000000000000000000000000000000000000000", "0x000000000000000000000000000000000000000000000000000000000000000a") // 10 in hex
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "", "0x2f745c59000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa0000000000000000000000000000000000000000000000000000000000000001", "0x000000000000000000000000000000000000000000000000000000000000000f") // 15 in hex

	tokenID, err := contract.TokenOfOwnerByIndex(meshtests.FirstSoloAddress, big.NewInt(0), "")
	if err != nil {
		t.Errorf("TokenOfOwnerByIndex() error = %v, want nil", err)
	}

	expectedTokenID := big.NewInt(10)
	if tokenID.Cmp(expectedTokenID) != 0 {
		t.Errorf("TokenOfOwnerByIndex() = %v, want %v", tokenID, expectedTokenID)
	}

	tokenID, err = contract.TokenOfOwnerByIndex(meshtests.FirstSoloAddress, big.NewInt(1), "")
	if err != nil {
		t.Errorf("TokenOfOwnerByIndex() error = %v, want nil", err)
	}

	expectedTokenID = big.NewInt(15)
	if tokenID.Cmp(expectedTokenID) != 0 {
		t.Errorf("TokenOfOwnerByIndex() = %v, want %v", tokenID, expectedTokenID)
	}
}

func TestStargateNFTContract_GetAllTokenIDByOwner(t *testing.T) {
	mockClient := thor.NewMockVeChainClient()
	contract, _ := NewStargateNFTContract("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", mockClient)

	// Mock BalanceOf to return 3
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "", "0x70a08231000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa", "0x0000000000000000000000000000000000000000000000000000000000000003") // 3 in hex

	// Mock TokenOfOwnerByIndex for indices 0, 1, 2
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "", "0x2f745c59000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa0000000000000000000000000000000000000000000000000000000000000000", "0x0000000000000000000000000000000000000000000000000000000000000014") // 20 in hex
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "", "0x2f745c59000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa0000000000000000000000000000000000000000000000000000000000000001", "0x0000000000000000000000000000000000000000000000000000000000000019") // 25 in hex
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "", "0x2f745c59000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa0000000000000000000000000000000000000000000000000000000000000002", "0x000000000000000000000000000000000000000000000000000000000000001e") // 30 in hex

	tokenIDs, err := contract.GetAllTokenIDByOwner(meshtests.FirstSoloAddress, "")
	if err != nil {
		t.Errorf("GetAllTokenIDByOwner() error = %v, want nil", err)
	}

	expectedTokenIDs := []*big.Int{big.NewInt(20), big.NewInt(25), big.NewInt(30)}
	if len(tokenIDs) != len(expectedTokenIDs) {
		t.Errorf("GetAllTokenIDByOwner() = %v, want %v", tokenIDs, expectedTokenIDs)
	}

	for i, tokenID := range tokenIDs {
		if tokenID.Cmp(expectedTokenIDs[i]) != 0 {
			t.Errorf("GetAllTokenIDByOwner()[%d] = %v, want %v", i, tokenID, expectedTokenIDs[i])
		}
	}
}

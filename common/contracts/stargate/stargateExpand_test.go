package stargate

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common/math"
	meshtests "github.com/vechain/mesh/tests"
	"github.com/vechain/mesh/thor"
	"github.com/vechain/thor/v2/api"
)

func getMockClient() *thor.MockVeChainClient {
	mockClient := thor.NewMockVeChainClient()

	// Mock the contract call result for key "delegator-contract-address"
	mockClient.SetMockCallResultWithCall("0x0000000000000000000000000000506172616d73", "", "0x8eaa6ac000000000000064656c656761746f722d636f6e74726163742d61646472657373", "0x00000000000000000000000003c557be98123fdb6fad325328ac6eb77de7248c")
	// Mock the account info for the stargate contract address
	mockClient.SetMockAccount("0x03c557be98123fdb6fad325328ac6eb77de7248c", "", &api.Account{
		Balance: func() *math.HexOrDecimal256 {
			val, _ := new(big.Int).SetString("0", 10)
			hexVal := math.HexOrDecimal256(*val)
			return &hexVal
		}(),
		Energy: func() *math.HexOrDecimal256 {
			val, _ := new(big.Int).SetString("0", 10)
			hexVal := math.HexOrDecimal256(*val)
			return &hexVal
		}(), // 500 VTHO
		HasCode: true})
	// Mock the contract call result for GetStargateNFTContract
	mockClient.SetMockCallResultWithCall("0x03c557be98123fdb6fad325328ac6eb77de7248c", "", "0xcf08a71c", "0x0000000000000000000000001856c533ac2d94340aaa8544d35a5c1d4a21dee7")
	// Mock the account info for the stargateNFT contract address
	mockClient.SetMockAccount("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "", &api.Account{
		Balance: func() *math.HexOrDecimal256 {
			val, _ := new(big.Int).SetString("0", 10)
			hexVal := math.HexOrDecimal256(*val)
			return &hexVal
		}(),
		Energy: func() *math.HexOrDecimal256 {
			val, _ := new(big.Int).SetString("0", 10)
			hexVal := math.HexOrDecimal256(*val)
			return &hexVal
		}(),
		HasCode: true})

	return mockClient
}

func TestNewStargateExpand(t *testing.T) {

	mockClient := getMockClient()

	expand, err := NewStargateExpand(mockClient)
	if err != nil {
		t.Errorf("NewStargateExpand() error = %v, want nil", err)
	}

	if expand == nil {
		t.Errorf("NewStargateExpand() contract = nil, want non-nil")
	}

	if expand.paramsContract == nil {
		t.Errorf("NewStargateExpand() paramsContract = nil, want non-nil")
	}

	if expand.stargateContract == nil {
		t.Errorf("NewStargateExpand() stargateContract = nil, want non-nil")
	}

	if expand.stargateNFTContract == nil {
		t.Errorf("NewStargateExpand() stargateNFTContract = nil, want non-nil")
	}
}

func TestStargateExpand_OwnerTotalVETStaked(t *testing.T) {

	mockClient := getMockClient()

	// Test successful call - return properly encoded ABI uint256
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "", "0xa780f539000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa", "0x0000000000000000000000000000000000000000000000000000000005f5e100")     // 100000000 in hex
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "1000", "0xa780f539000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa", "0x0000000000000000000000000000000000000000000000000000000000000000") // 0 in hex

	expand, _ := NewStargateExpand(mockClient)
	totalVetStaked, err := expand.OwnerTotalVETStaked(meshtests.FirstSoloAddress, "")
	if err != nil {
		t.Errorf("OwnerTotalVETStaked() error = %v, want nil", err)
	}

	expectedStaked := big.NewInt(100000000)
	if totalVetStaked.Cmp(expectedStaked) != 0 {
		t.Errorf("OwnerTotalVETStaked() = %v, want %v", totalVetStaked, expectedStaked)
	}

	totalVetStaked, err = expand.OwnerTotalVETStaked(meshtests.FirstSoloAddress, "1000")
	if err != nil {
		t.Errorf("OwnerTotalVETStaked() error = %v, want nil", err)
	}

	expectedStaked = big.NewInt(0)
	if totalVetStaked.Cmp(expectedStaked) != 0 {
		t.Errorf("OwnerTotalVETStaked() = %v, want %v", totalVetStaked, expectedStaked)
	}
}

func TestStargateExpand_ClaimableTotalRewardsByOwner(t *testing.T) {

	mockClient := getMockClient()

	// Mock the contract call result for balanceOf to return 2 tokens owned by the address
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "", "0x70a08231000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa", "0x0000000000000000000000000000000000000000000000000000000000000002")
	// Mock the contract call result for tokenOfOwnerByIndex to return token IDs 1 and 16
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "", "0x2f745c59000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa0000000000000000000000000000000000000000000000000000000000000000", "0x0000000000000000000000000000000000000000000000000000000000000001") // token ID 1
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "", "0x2f745c59000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa0000000000000000000000000000000000000000000000000000000000000001", "0x0000000000000000000000000000000000000000000000000000000000000010") // token ID 16

	// Mock the contract call result for claimable rewards for token ID 1 and 16
	mockClient.SetMockCallResultWithCall("0x03c557be98123fdb6fad325328ac6eb77de7248c", "", "0x9835fc7e0000000000000000000000000000000000000000000000000000000000000001", "0x0000000000000000000000000000000000000000000000000000000005f5e100") // 100,000,000 in hex
	mockClient.SetMockCallResultWithCall("0x03c557be98123fdb6fad325328ac6eb77de7248c", "", "0x9835fc7e0000000000000000000000000000000000000000000000000000000000000010", "0x0000000000000000000000000000000000000000000000000000000001234567") // 19,088,743 in hex

	expand, _ := NewStargateExpand(mockClient)
	totalRewards, err := expand.ClaimableTotalRewardsByOwner(meshtests.FirstSoloAddress, "")
	if err != nil {
		t.Errorf("ClaimableTotalRewardsByOwner() error = %v, want nil", err)
	}

	expectedRewards := big.NewInt(119088743)
	if totalRewards.Cmp(expectedRewards) != 0 {
		t.Errorf("ClaimableTotalRewardsByOwner() = %v, want %v", totalRewards, expectedRewards)
	}

}

func TestStargateExpand_LockedTotalRewardsByOwner(t *testing.T) {

	mockClient := getMockClient()

	// Mock the contract call result for balanceOf to return 2 tokens owned by the address
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "", "0x70a08231000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa", "0x0000000000000000000000000000000000000000000000000000000000000002")
	// Mock the contract call result for tokenOfOwnerByIndex to return token IDs 1 and 16
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "", "0x2f745c59000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa0000000000000000000000000000000000000000000000000000000000000000", "0x0000000000000000000000000000000000000000000000000000000000000001") // token ID 1
	mockClient.SetMockCallResultWithCall("0x1856c533ac2d94340aaa8544d35a5c1d4a21dee7", "", "0x2f745c59000000000000000000000000f077b491b355e64048ce21e3a6fc4751eeea77fa0000000000000000000000000000000000000000000000000000000000000001", "0x0000000000000000000000000000000000000000000000000000000000000010") // token ID 16

	// Mock the contract call result for locked rewards for token ID 1 and 16
	mockClient.SetMockCallResultWithCall("0x03c557be98123fdb6fad325328ac6eb77de7248c", "", "0xc728b7400000000000000000000000000000000000000000000000000000000000000001", "0x0000000000000000000000000000000000000000000000000000000000000001") // 1 in hex
	mockClient.SetMockCallResultWithCall("0x03c557be98123fdb6fad325328ac6eb77de7248c", "", "0xc728b7400000000000000000000000000000000000000000000000000000000000000010", "0x00000000000000000000000000000000000000000000000000000000001f8331") // 305,419,896 in hex

	expand, _ := NewStargateExpand(mockClient)
	totalRewards, err := expand.LockedTotalRewardsByOwner(meshtests.FirstSoloAddress, "")
	if err != nil {
		t.Errorf("LockedTotalRewardsByOwner() error = %v, want nil", err)
	}

	expectedRewards := big.NewInt(2065202)
	if totalRewards.Cmp(expectedRewards) != 0 {
		t.Errorf("LockedTotalRewardsByOwner() = %v, want %v", totalRewards, expectedRewards)
	}

}

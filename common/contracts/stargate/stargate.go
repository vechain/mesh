package stargate

import (
	"fmt"
	"math/big"

	ethcommon "github.com/ethereum/go-ethereum/common"
	"github.com/vechain/mesh/common/contracts"
	meshthor "github.com/vechain/mesh/thor"
	"github.com/vechain/thor/v2/abi"
	thor "github.com/vechain/thor/v2/thor"
)

type StargateContract struct {
	address string
	abi     *abi.ABI
	client  meshthor.VeChainClientInterface
}

func NewStargateContract(address string, client meshthor.VeChainClientInterface) (*StargateContract, error) {
	abiPath := "compiled/stargate.abi"
	abiBytes := contracts.MustABI(abiPath)
	contractABI, err := abi.New(abiBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to create ABI: %w", err)
	}
	return &StargateContract{
		address: address,
		abi:     contractABI,
		client:  client,
	}, nil
}

func (c *StargateContract) GetStargateNFTContract() (*thor.Address, error) {
	result, err := contracts.CallContractMethod[ethcommon.Address](c.client, *c.abi, c.address, "", "getStargateNFTContract")
	if err != nil {
		return nil, fmt.Errorf("failed to call decimals: %w", err)
	}
	stargateNFTAddr := thor.BytesToAddress(result.Bytes())
	return &stargateNFTAddr, nil
}

func (c *StargateContract) ClaimableRewardsByTokenID(id *big.Int) (*big.Int, error) {
	params := []any{}
	params = append(params, id)

	result, err := contracts.CallContractMethod[big.Int](c.client, *c.abi, c.address, "", "claimableRewards", params...)
	if err != nil {
		return nil, fmt.Errorf("failed to call claimableRewards: %w", err)
	}
	return result, nil
}

func (c *StargateContract) LockedRewardsByTokenID(id *big.Int) (*big.Int, error) {
	params := []any{}
	params = append(params, id)

	result, err := contracts.CallContractMethod[big.Int](c.client, *c.abi, c.address, "", "lockedRewards", params...)
	if err != nil {
		return nil, fmt.Errorf("failed to call lockedRewards: %w", err)
	}
	return result, nil
}

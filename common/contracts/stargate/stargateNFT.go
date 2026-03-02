package stargate

import (
	"fmt"
	"math/big"

	"github.com/vechain/mesh/common/contracts"
	meshthor "github.com/vechain/mesh/thor"
	"github.com/vechain/thor/v2/abi"
	"github.com/vechain/thor/v2/thor"
)

type StargateNFTContract struct {
	address string
	abi     *abi.ABI
	client  meshthor.VeChainClientInterface
}

func NewStargateNFTContract(address string, client meshthor.VeChainClientInterface) (*StargateNFTContract, error) {
	abiPath := "compiled/stargateNFT.abi"
	abiBytes := contracts.MustABI(abiPath)
	contractABI, err := abi.New(abiBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to create ABI: %w", err)
	}
	return &StargateNFTContract{
		address: address,
		abi:     contractABI,
		client:  client,
	}, nil
}

func (c *StargateNFTContract) OwnerTotalVetStaked(address string, revision string) (*big.Int, error) {
	params := []any{}

	ownerAddr, err := thor.ParseAddress(address)
	if err != nil {
		return nil, fmt.Errorf("invalid owner address: %w", err)
	}

	params = append(params, ownerAddr)

	result, err := contracts.CallContractMethod[big.Int](c.client, *c.abi, c.address, revision, "ownerTotalVetStaked", params...)
	if err != nil {
		return nil, fmt.Errorf("failed to call ownerTotalVetStaked: %w", err)
	}
	return result, nil
}

func (c *StargateNFTContract) BalanceOf(address string, revision string) (*big.Int, error) {
	params := []any{}

	ownerAddr, err := thor.ParseAddress(address)
	if err != nil {
		return nil, fmt.Errorf("invalid owner address: %w", err)
	}

	params = append(params, ownerAddr)

	result, err := contracts.CallContractMethod[big.Int](c.client, *c.abi, c.address, revision, "balanceOf", params...)
	if err != nil {
		return nil, fmt.Errorf("failed to call balanceOf: %w", err)
	}
	return result, nil
}

func (c *StargateNFTContract) TokenOfOwnerByIndex(address string, index *big.Int, revision string) (*big.Int, error) {
	params := []any{}

	ownerAddr, err := thor.ParseAddress(address)
	if err != nil {
		return nil, fmt.Errorf("invalid owner address: %w", err)
	}

	params = append(params, ownerAddr)
	params = append(params, index)

	result, err := contracts.CallContractMethod[big.Int](c.client, *c.abi, c.address, revision, "tokenOfOwnerByIndex", params...)
	if err != nil {
		return nil, fmt.Errorf("failed to call tokenOfOwnerByIndex: %w", err)
	}
	return result, nil
}

func (c *StargateNFTContract) GetAllTokenIDByOwner(address string, revision string) ([]*big.Int, error) {
	balance, err := c.BalanceOf(address, revision)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}

	tokenIDs := make([]*big.Int, 0, balance.Int64())
	for i := int64(0); i < balance.Int64(); i++ {
		tokenID, err := c.TokenOfOwnerByIndex(address, big.NewInt(i), revision)
		if err != nil {
			return nil, fmt.Errorf("failed to get token ID at index %d: %w", i, err)
		}
		tokenIDs = append(tokenIDs, tokenID)
	}
	return tokenIDs, nil
}

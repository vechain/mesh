package vip180

import (
	"fmt"
	"math/big"

	"github.com/vechain/mesh/common/contracts"
	meshthor "github.com/vechain/mesh/thor"
	"github.com/vechain/thor/v2/abi"
	"github.com/vechain/thor/v2/thor"
)

type VIP180Contract struct {
	address string
	abi     *abi.ABI
	client  meshthor.VeChainClientInterface
}

func NewVIP180Contract(address string, client meshthor.VeChainClientInterface) (*VIP180Contract, error) {
	abiPath := "compiled/IVIP180.abi"
	abiBytes := contracts.MustABI(abiPath)
	contractABI, err := abi.New(abiBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to create ABI: %w", err)
	}
	return &VIP180Contract{
		address: address,
		abi:     contractABI,
		client:  client,
	}, nil
}

func (c *VIP180Contract) Symbol() (string, error) {
	result, err := contracts.CallContractMethod[string](c.client, *c.abi, c.address, "", "symbol")
	if err != nil {
		return "", fmt.Errorf("failed to call symbol: %w", err)
	}
	return *result, nil
}

func (c *VIP180Contract) Name() (string, error) {
	result, err := contracts.CallContractMethod[string](c.client, *c.abi, c.address, "", "name")
	if err != nil {
		return "", fmt.Errorf("failed to call name: %w", err)
	}
	return *result, nil
}

func (c *VIP180Contract) Decimals() (uint8, error) {
	result, err := contracts.CallContractMethod[uint8](c.client, *c.abi, c.address, "", "decimals")
	if err != nil {
		return 0, fmt.Errorf("failed to call decimals: %w", err)
	}
	return *result, nil
}

func (c *VIP180Contract) TotalSupply(revision string) (*big.Int, error) {
	result, err := contracts.CallContractMethod[big.Int](c.client, *c.abi, c.address, revision, "totalSupply")
	if err != nil {
		return nil, fmt.Errorf("failed to call totalSupply: %w", err)
	}
	return result, nil
}

func (c *VIP180Contract) BalanceOf(address string, revision string) (*big.Int, error) {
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

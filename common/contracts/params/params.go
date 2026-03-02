package params

import (
	"fmt"
	"math/big"

	"github.com/vechain/mesh/common/contracts"
	meshthor "github.com/vechain/mesh/thor"
	"github.com/vechain/thor/v2/abi"
	"github.com/vechain/thor/v2/thor"
)

type ParamsContract struct {
	address string
	abi     *abi.ABI
	client  meshthor.VeChainClientInterface
}

func NewParamsContract(address string, client meshthor.VeChainClientInterface) (*ParamsContract, error) {
	abiPath := "compiled/params.abi"
	abiBytes := contracts.MustABI(abiPath)
	contractABI, err := abi.New(abiBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to create ABI: %w", err)
	}
	return &ParamsContract{
		address: address,
		abi:     contractABI,
		client:  client,
	}, nil
}

func (c *ParamsContract) Get(key string) (*big.Int, error) {
	params := []any{}
	keyBytes := thor.BytesToBytes32([]byte(key)).Bytes()
	var bytes32Data [32]byte
	copy(bytes32Data[:], keyBytes)
	params = append(params, bytes32Data)

	result, err := contracts.CallContractMethod[big.Int](c.client, *c.abi, c.address, "", "get", params...)
	if err != nil {
		return nil, fmt.Errorf("failed to call get: %w", err)
	}
	return result, nil

}

package stargate

import (
	"fmt"
	"math/big"

	"github.com/vechain/mesh/common"
	"github.com/vechain/mesh/common/contracts/params"
	meshthor "github.com/vechain/mesh/thor"
	thor "github.com/vechain/thor/v2/thor"
)

type Stargate struct {
	paramsContract      *params.ParamsContract
	stargateContract    *StargateContract
	stargateNFTContract *StargateNFTContract
}

func NewStargateExpand(client meshthor.VeChainClientInterface) (*Stargate, error) {
	paramsContract, err := params.NewParamsContract(common.BuildinParamsAddress, client)
	if err != nil {
		return nil, err
	}

	val, err := paramsContract.Get(common.KeyDelegatorContract)
	if err != nil {
		return nil, err
	}
	stargateAddr := thor.BytesToAddress(val.Bytes())
	if stargateAddr.IsZero() {
		return nil, fmt.Errorf("Stargate is not active yet")
	}
	acc, err := client.GetAccount(stargateAddr.String())
	if err != nil || acc == nil {
		return nil, fmt.Errorf("failed to get stargate contract account info: %w", err)
	}

	if !acc.HasCode {
		return nil, fmt.Errorf("the account %s is not a smart contract", stargateAddr.String())
	}

	stargateContract, err := NewStargateContract(stargateAddr.String(), client)
	if err != nil {
		return nil, fmt.Errorf("failed to create stargate contract instance: %w", err)
	}

	stargateNFTAddr, err := stargateContract.GetStargateNFTContract()
	if err != nil || stargateNFTAddr == nil || stargateNFTAddr.IsZero() {
		return nil, fmt.Errorf("failed to get stargateNFT contract address: %w", err)
	}

	acc, err = client.GetAccount(stargateNFTAddr.String())
	if err != nil || acc == nil {
		return nil, fmt.Errorf("failed to get stargateNFT contract account info: %w", err)
	}

	if !acc.HasCode {
		return nil, fmt.Errorf("the account %s is not a smart contract", stargateNFTAddr.String())
	}

	stargateNFTContract, err := NewStargateNFTContract(stargateNFTAddr.String(), client)
	if err != nil {
		return nil, fmt.Errorf("failed to create stargateNFT contract instance: %w", err)
	}

	return &Stargate{
		paramsContract:      paramsContract,
		stargateContract:    stargateContract,
		stargateNFTContract: stargateNFTContract,
	}, nil

}

func (c *Stargate) OwnerTotalVETStaked(address string, revision string) (*big.Int, error) {
	return c.stargateNFTContract.OwnerTotalVetStaked(address, revision)
}

func (c *Stargate) ClaimableTotalRewardsByOwner(address string, revision string) (*big.Int, error) {
	total := big.NewInt(0)
	tokenIDs, err := c.stargateNFTContract.GetAllTokenIDByOwner(address, revision)
	if err != nil {
		return nil, fmt.Errorf("failed to get token IDs by owner: %w", err)
	}

	for _, tokenID := range tokenIDs {
		reward, err := c.stargateContract.ClaimableRewardsByTokenID(tokenID)
		if err != nil {
			return nil, fmt.Errorf("failed to get claimable rewards by token ID: %w", err)
		}
		total.Add(total, reward)
	}

	return total, nil
}

func (c *Stargate) LockedTotalRewardsByOwner(address string, revision string) (*big.Int, error) {
	total := big.NewInt(0)
	tokenIDs, err := c.stargateNFTContract.GetAllTokenIDByOwner(address, revision)
	if err != nil {
		return nil, fmt.Errorf("failed to get token IDs by owner: %w", err)
	}

	for _, tokenID := range tokenIDs {
		reward, err := c.stargateContract.LockedRewardsByTokenID(tokenID)
		if err != nil {
			return nil, fmt.Errorf("failed to get locked rewards by token ID: %w", err)
		}
		total.Add(total, reward)
	}

	return total, nil
}

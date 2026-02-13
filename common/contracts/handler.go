package contracts

import (
	"fmt"

	"github.com/vechain/mesh/common/crypto"
	meshthor "github.com/vechain/mesh/thor"
	"github.com/vechain/thor/v2/abi"
)

func DecodeResult[T any](method abi.Method, data string) (*T, error) {
	dataBytes, err := crypto.DecodeHexStringWithPrefix(data)
	if err != nil {
		return nil, fmt.Errorf("failed to decode hex result for %s: %w, %s", method.Name(), err, data)
	}

	var val = new(T)

	err = method.DecodeOutput(dataBytes, &val)
	if err != nil {
		return nil, fmt.Errorf("failed to decode result for %s: %w", method.Name(), err)
	}
	return val, nil
}

func CallContractMethod[T any](client meshthor.VeChainClientInterface, abi abi.ABI, address string, revision string, methodName string, params ...any) (*T, error) {
	method, exists := abi.MethodByName(methodName)
	if !exists {
		return nil, fmt.Errorf("method %s not found", methodName)
	}

	callData, err := method.EncodeInput(params...)
	if err != nil {
		return nil, fmt.Errorf("failed to encode %s call: %w", methodName, err)
	}

	result, err := client.CallContract(address, nil, fmt.Sprintf("0x%x", callData), revision)
	if err != nil {
		return nil, fmt.Errorf("failed to call %s: %w", methodName, err)
	}

	return DecodeResult[T](*method, result)
}

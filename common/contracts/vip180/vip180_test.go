package vip180

import (
	"errors"
	"fmt"
	"math/big"
	"testing"

	meshtests "github.com/vechain/mesh/tests"
	meshthor "github.com/vechain/mesh/thor"
)

func TestNewVIP180Contract(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()

	contract, err := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)
	if err != nil {
		t.Errorf("NewVIP180Contract() error = %v, want nil", err)
	}

	if contract == nil || contract.address != "0x1234567890123456789012345678901234567890" {
		t.Errorf("NewVIP180Contract() address = %v, want 0x1234567890123456789012345678901234567890", contract.address)
	}
}

func TestVIP180Contract_Symbol(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test successful symbol call - return properly encoded ABI string for "USDT"
	// Format: offset(32) + length(32) + data(padded to 32)
	mockClient.SetMockCallResult("0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000045553445400000000000000000000000000000000000000000000000000000000")

	symbol, err := contract.Symbol()
	if err != nil {
		t.Errorf("Symbol() error = %v, want nil", err)
	}

	if symbol != "USDT" {
		t.Errorf("Symbol() = %v, want USDT", symbol)
	}
}

func TestVIP180Contract_Symbol_Error(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test error case
	mockClient.SetMockError(errors.New("contract call failed"))

	_, err := contract.Symbol()
	if err == nil {
		t.Errorf("Symbol() error = nil, want error")
	}
}

func TestVIP180Contract_Decimals(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test successful decimals call (18 decimals) - properly encoded uint8
	mockClient.SetMockCallResult("0x0000000000000000000000000000000000000000000000000000000000000012")

	decimals, err := contract.Decimals()
	if err != nil {
		t.Errorf("Decimals() error = %v, want nil", err)
	}

	if decimals != 18 {
		t.Errorf("Decimals() = %v, want 18", decimals)
	}
}

func TestVIP180Contract_Decimals_Error(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test error case
	mockClient.SetMockError(errors.New("contract call failed"))

	_, err := contract.Decimals()
	if err == nil {
		t.Errorf("Decimals() error = nil, want error")
	}
}

func TestVIP180Contract_BalanceOf(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test successful balance call - properly encoded uint256 (32 bytes)
	mockClient.ResetMockCallResultWithRevision("0x0000000000000000000000000000000000000000000000000de0b6b3a7640000", "")
	mockClient.ResetMockCallResultWithRevision("0x00000000000000000000000000000000000000000000000029a2241af62c0000", "10000")

	balance, err := contract.BalanceOf(meshtests.FirstSoloAddress, "")
	if err != nil {
		t.Errorf("BalanceOf() error = %v, want nil", err)
	}

	expected := "1000000000000000000"
	if balance.String() != expected {
		t.Errorf("BalanceOf() = %v, want %v", balance.String(), expected)
	}

	balance, err = contract.BalanceOf(meshtests.FirstSoloAddress, "10000")
	if err != nil {
		t.Errorf("BalanceOf() error = %v, want nil", err)
	}

	expected = "3000000000000000000"
	if balance.String() != expected {
		t.Errorf("BalanceOf() = %v, want %v", balance.String(), expected)
	}
}

func TestVIP180Contract_BalanceOf_Error(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test error case
	mockClient.SetMockError(errors.New("contract call failed"))

	_, err := contract.BalanceOf(meshtests.FirstSoloAddress, "")
	if err == nil {
		t.Errorf("BalanceOf() error = nil, want error")
	}
}

func TestVIP180Contract_Name(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test successful name call - return properly encoded ABI string for "Test Token"
	mockClient.SetMockCallResult("0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000a5465737420546f6b656e00000000000000000000000000000000000000000000")

	name, err := contract.Name()
	if err != nil {
		t.Errorf("Name() error = %v, want nil", err)
	}

	if name != "Test Token" {
		t.Errorf("Name() = %v, want Test Token", name)
	}
}

func TestVIP180Contract_Name_Error(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test error case
	mockClient.SetMockError(fmt.Errorf("contract call failed"))

	_, err := contract.Name()
	if err == nil {
		t.Errorf("Name() error = nil, want error")
	}
}

func TestVIP180Contract_TotalSupply(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test successful totalSupply call - return properly encoded uint256
	mockClient.SetMockCallResult("0x0000000000000000000000000000000000000000000000000000000000000001")

	totalSupply, err := contract.TotalSupply()
	if err != nil {
		t.Errorf("TotalSupply() error = %v, want nil", err)
	}

	expected := big.NewInt(1)
	if totalSupply.Cmp(expected) != 0 {
		t.Errorf("TotalSupply() = %v, want %v", totalSupply, expected)
	}
}

func TestVIP180Contract_TotalSupply_Error(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test error case
	mockClient.SetMockError(fmt.Errorf("contract call failed"))

	_, err := contract.TotalSupply()
	if err == nil {
		t.Errorf("TotalSupply() error = nil, want error")
	}
}

// Test decode error cases
func TestVIP180Contract_DecodeStringResult_InvalidHex(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test with invalid hex
	mockClient.SetMockCallResult("0xINVALID_HEX")

	_, err := contract.Symbol()
	if err == nil {
		t.Errorf("Symbol() with invalid hex error = nil, want error")
	}
}

func TestVIP180Contract_DecodeInt32Result_InvalidHex(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test with invalid hex
	mockClient.SetMockCallResult("0xZZZZ")

	_, err := contract.Decimals()
	if err == nil {
		t.Errorf("Decimals() with invalid hex error = nil, want error")
	}
}

func TestVIP180Contract_DecodeBigIntResult_InvalidHex(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test with invalid hex
	mockClient.SetMockCallResult("0xGGGG")

	_, err := contract.TotalSupply()
	if err == nil {
		t.Errorf("TotalSupply() with invalid hex error = nil, want error")
	}
}

func TestVIP180Contract_BalanceOf_InvalidAddress(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test with invalid address
	_, err := contract.BalanceOf("invalid-address", "")
	if err == nil {
		t.Errorf("BalanceOf() with invalid address error = nil, want error")
	}
}

func TestVIP180Contract_DecodeStringResult_InvalidDecode(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test with valid hex but invalid ABI encoding (too short)
	mockClient.SetMockCallResult("0x00")

	_, err := contract.Symbol()
	if err == nil {
		t.Errorf("Symbol() with invalid ABI encoding error = nil, want error")
	}
}

func TestVIP180Contract_DecodeInt32Result_InvalidDecode(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test with valid hex but invalid ABI encoding (empty)
	mockClient.SetMockCallResult("0x")

	_, err := contract.Decimals()
	if err == nil {
		t.Errorf("Decimals() with invalid ABI encoding error = nil, want error")
	}
}

func TestVIP180Contract_DecodeBigIntResult_InvalidDecode(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test with valid hex but invalid ABI encoding (too short)
	mockClient.SetMockCallResult("0x00")

	_, err := contract.TotalSupply()
	if err == nil {
		t.Errorf("TotalSupply() with invalid ABI encoding error = nil, want error")
	}
}

func TestVIP180Contract_BalanceOf_InvalidDecodedResult(t *testing.T) {
	mockClient := meshthor.NewMockVeChainClient()
	contract, _ := NewVIP180Contract("0x1234567890123456789012345678901234567890", mockClient)

	// Test with valid hex but invalid ABI encoding
	mockClient.SetMockCallResult("0x01")

	_, err := contract.BalanceOf(meshtests.FirstSoloAddress, "")
	if err == nil {
		t.Errorf("BalanceOf() with invalid ABI encoding error = nil, want error")
	}
}

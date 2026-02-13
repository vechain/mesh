package contracts

import (
	"testing"
)

func TestEmbeddedFiles(t *testing.T) {
	files := []struct {
		name     string
		minSize  int
		isHexBin bool
	}{
		{"compiled/IVIP180.abi", 1, false},
		{"compiled/IVIP180.bin", 0, false},
		{"compiled/VIP180.abi", 1, false},
		{"compiled/VIP180.bin", 1, true},
		{"compiled/params.abi", 1, false},
		{"compiled/stargate.abi", 1, false},
		{"compiled/stargateNFT.abi", 1, false},
	}

	for _, f := range files {
		t.Run(f.name, func(t *testing.T) {
			data, err := fs.ReadFile(f.name)
			if err != nil {
				t.Fatalf("failed to read embedded file %s: %v", f.name, err)
			}
			if len(data) < f.minSize {
				t.Errorf("embedded file %s is too small: got %d bytes, want at least %d", f.name, len(data), f.minSize)
			}
		})
	}
}

func TestMustABI(t *testing.T) {
	abis := []string{
		"compiled/IVIP180.abi",
		"compiled/VIP180.abi",
		"compiled/params.abi",
		"compiled/stargate.abi",
		"compiled/stargateNFT.abi",
	}

	for _, name := range abis {
		t.Run(name, func(t *testing.T) {
			data := MustABI(name)
			if len(data) == 0 {
				t.Errorf("MustABI(%s) returned empty data", name)
			}
		})
	}
}

func TestMustBIN(t *testing.T) {
	data := MustBIN("compiled/VIP180.bin")
	if len(data) == 0 {
		t.Error("MustBIN(compiled/VIP180.bin) returned empty data")
	}
}

func TestMustABI_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("MustABI with non-existent file should panic")
		}
	}()
	MustABI("compiled/nonexistent.abi")
}

func TestMustBIN_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("MustBIN with non-existent file should panic")
		}
	}()
	MustBIN("compiled/nonexistent.bin")
}

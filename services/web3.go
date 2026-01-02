package services

import (
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

type Web3Service struct{}

func NewWeb3Service() *Web3Service {
	return &Web3Service{}
}

// VerifySignature verifies an Ethereum signature against a message and address
func (w *Web3Service) VerifySignature(address, message, signature string) (bool, error) {
	// Clean up the address
	if !common.IsHexAddress(address) {
		return false, fmt.Errorf("invalid Ethereum address format")
	}
	
	// Clean up the signature
	signature = strings.TrimPrefix(signature, "0x")
	if len(signature) != 130 { // 65 bytes * 2 hex chars
		return false, fmt.Errorf("invalid signature length")
	}

	// Decode the signature
	sigBytes, err := hex.DecodeString(signature)
	if err != nil {
		return false, fmt.Errorf("failed to decode signature: %w", err)
	}

	// Ethereum signatures have v at the end, but we need it to be 0 or 1
	if sigBytes[64] >= 27 {
		sigBytes[64] -= 27
	}

	// Create the message hash (Ethereum signed message format)
	messageHash := w.createEthereumMessageHash(message)

	// Recover the public key from the signature
	pubKey, err := crypto.SigToPub(messageHash, sigBytes)
	if err != nil {
		return false, fmt.Errorf("failed to recover public key: %w", err)
	}

	// Get the address from the public key
	recoveredAddress := crypto.PubkeyToAddress(*pubKey)

	// Compare addresses (case-insensitive)
	expectedAddress := common.HexToAddress(address)
	
	return strings.EqualFold(recoveredAddress.Hex(), expectedAddress.Hex()), nil
}

// createEthereumMessageHash creates the hash that Ethereum uses for signed messages
func (w *Web3Service) createEthereumMessageHash(message string) []byte {
	// Ethereum signed message format: "\x19Ethereum Signed Message:\n" + len(message) + message
	prefix := fmt.Sprintf("\x19Ethereum Signed Message:\n%d", len(message))
	fullMessage := prefix + message
	return crypto.Keccak256([]byte(fullMessage))
}

// IsValidEthereumAddress checks if a string is a valid Ethereum address
func (w *Web3Service) IsValidEthereumAddress(address string) bool {
	return common.IsHexAddress(address)
}

// NormalizeAddress normalizes an Ethereum address to lowercase
func (w *Web3Service) NormalizeAddress(address string) string {
	if !common.IsHexAddress(address) {
		return ""
	}
	return strings.ToLower(common.HexToAddress(address).Hex())
}

// RecoverAddressFromSignature recovers the Ethereum address from a signature and message
func (w *Web3Service) RecoverAddressFromSignature(message, signature string) (string, error) {
	// Clean up the signature
	signature = strings.TrimPrefix(signature, "0x")
	if len(signature) != 130 {
		return "", fmt.Errorf("invalid signature length")
	}

	// Decode the signature
	sigBytes, err := hex.DecodeString(signature)
	if err != nil {
		return "", fmt.Errorf("failed to decode signature: %w", err)
	}

	// Adjust v value
	if sigBytes[64] >= 27 {
		sigBytes[64] -= 27
	}

	// Create the message hash
	messageHash := w.createEthereumMessageHash(message)

	// Recover the public key
	pubKey, err := crypto.SigToPub(messageHash, sigBytes)
	if err != nil {
		return "", fmt.Errorf("failed to recover public key: %w", err)
	}

	// Get the address from the public key
	recoveredAddress := crypto.PubkeyToAddress(*pubKey)
	
	return recoveredAddress.Hex(), nil
}

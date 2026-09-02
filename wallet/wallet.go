package wallet

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"errors"
)

type Wallet struct {
	PrivateKey ed25519.PrivateKey
	PublicKey  ed25519.PublicKey
	Address    string
}

// NewWallet generates a fresh Ed25519 key pair and derives the hex address
func NewWallet() (*Wallet, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}

	address := hex.EncodeToString(pub)

	return &Wallet{
		PrivateKey: priv,
		PublicKey:  pub,
		Address:    address,
	}, nil
}

// Sign signs arbitrary data bytes using the Ed25519 private key
func (w *Wallet) Sign(data []byte) string {
	sig := ed25519.Sign(w.PrivateKey, data)
	return hex.EncodeToString(sig)
}

// VerifySignature validates that an Ed25519 signature is authentic for the given data and public key
func VerifySignature(pubKeyHex string, data []byte, sigHex string) bool {
	pubBytes, err := hex.DecodeString(pubKeyHex)
	if err != nil || len(pubBytes) != ed25519.PublicKeySize {
		return false
	}

	sigBytes, err := hex.DecodeString(sigHex)
	if err != nil || len(sigBytes) != ed25519.SignatureSize {
		return false
	}

	return ed25519.Verify(pubBytes, data, sigBytes)
}

// KeyFromHex parses a hex-encoded private key string
func WalletFromPrivateKeyHex(privHex string) (*Wallet, error) {
	privBytes, err := hex.DecodeString(privHex)
	if err != nil || len(privBytes) != ed25519.PrivateKeySize {
		return nil, errors.New("invalid private key hex length")
	}

	priv := ed25519.PrivateKey(privBytes)
	pub := priv.Public().(ed25519.PublicKey)

	return &Wallet{
		PrivateKey: priv,
		PublicKey:  pub,
		Address:    hex.EncodeToString(pub),
	}, nil
}
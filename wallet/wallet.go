package wallet

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"math/big"
)

type Wallet struct {
	PrivateKey *ecdsa.PrivateKey
	PublicKey  []byte
	Address    string
}

// NewWallet මඟින් අලුත් Key Pair එකක් සහ Wallet Address එකක් සාදයි
func NewWallet() (*Wallet, error) {
	// P-256 Curve එක භාවිතයෙන් Private Key එක සාදයි
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}

	// Public Key එක Bytes වලට හැරවීම (X සහ Y ඛණ්ඩාංක එකතු කර)
	pubKeyBytes := append(privateKey.PublicKey.X.Bytes(), privateKey.PublicKey.Y.Bytes()...)

	// Public Key එක Hash කර Wallet Address එක සෑදීම
	hash := sha256.Sum256(pubKeyBytes)
	address := hex.EncodeToString(hash[:])[:20] // මුල් අකුරු 20 Address එක ලෙස ගනී

	return &Wallet{
		PrivateKey: privateKey,
		PublicKey:  pubKeyBytes,
		Address:    address,
	}, nil
}

// SignData මඟින් දත්තයකට Private Key එකෙන් අත්සනක් (Signature) තබයි
func (w *Wallet) Sign(data []byte) (string, error) {
	hash := sha256.Sum256(data)
	r, s, err := ecdsa.Sign(rand.Reader, w.PrivateKey, hash[:])
	if err != nil {
		return "", err
	}
	// R සහ S අගයන් එකතු කර signature string එක සාදයි
	signature := append(r.Bytes(), s.Bytes()...)
	return hex.EncodeToString(signature), nil
}

// VerifySignature මඟින් අත්සන නිවැරදිදැයි Public Key එක භාවිතයෙන් පරීක්ෂා කරයි
func VerifySignature(pubKeyBytes []byte, data []byte, sigHex string) bool {
	sigBytes, err := hex.DecodeString(sigHex)
	if err != nil || len(sigBytes) == 0 {
		return false
	}

	hash := sha256.Sum256(data)

	// Signature එකෙන් R සහ S වෙන් කරගැනීම
	halfLen := len(sigBytes) / 2
	var r, s big.Int
	r.SetBytes(sigBytes[:halfLen])
	s.SetBytes(sigBytes[halfLen:])

	// Public Key එකෙන් X සහ Y වෙන් කරගැනීම
	pubHalfLen := len(pubKeyBytes) / 2
	var x, y big.Int
	x.SetBytes(pubKeyBytes[:pubHalfLen])
	y.SetBytes(pubKeyBytes[pubHalfLen:])

	curve := elliptic.P256()
	rawPubKey := ecdsa.PublicKey{Curve: curve, X: &x, Y: &y}

	return ecdsa.Verify(&rawPubKey, hash[:], &r, &s)
}
package block

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type Transaction struct {
	ID        string  `json:"id"`
	Sender    string  `json:"sender"`    // Sender's Ed25519 Public Key (Hex)
	Recipient string  `json:"recipient"` // Recipient's Address (Hex)
	Amount    float64 `json:"amount"`
	Signature string  `json:"signature"`
}

// HashData returns the payload bytes to be signed
func (tx *Transaction) HashData() []byte {
	record := fmt.Sprintf("%s:%s:%.4f", tx.Sender, tx.Recipient, tx.Amount)
	h := sha256.Sum256([]byte(record))
	return h[:]
}

// CalculateID generates an SHA-256 identifier for de-duplication
func (tx *Transaction) CalculateID() string {
	record := fmt.Sprintf("%s:%s:%.4f:%s", tx.Sender, tx.Recipient, tx.Amount, tx.Signature)
	h := sha256.Sum256([]byte(record))
	return hex.EncodeToString(h[:])
}
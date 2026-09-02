package block

import (
	"crypto/sha256"
	"fmt"
)

type Transaction struct {
	Sender    string  `json:"sender"`
	Recipient string  `json:"recipient"`
	Amount    float64 `json:"amount"`
	PublicKey []byte  `json:"public_key,omitempty"`
	Signature string  `json:"signature,omitempty"`
}

// Transaction එකේ අත්සන් කිරීමට ගන්නා දත්ත (Payload Hash)
func (tx *Transaction) HashData() []byte {
	record := fmt.Sprintf("%s%s%f", tx.Sender, tx.Recipient, tx.Amount)
	hash := sha256.Sum256([]byte(record))
	return hash[:]
}
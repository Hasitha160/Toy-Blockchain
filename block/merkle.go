package block

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// Transaction එකක hash එක ගණනය කිරීම
func HashTransaction(tx Transaction) string {
	data := fmt.Sprintf("%s%s%f%s", tx.Sender, tx.Recipient, tx.Amount, tx.Signature)
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

// BuildMerkleRoot මඟින් transactions ලැයිස්තුවකින් Merkle Root එක ගණනය කරයි
func BuildMerkleRoot(txs []Transaction) string {
	if len(txs) == 0 {
		return ""
	}

	// 1. සියලුම Transactions වල Leaf hashes සෑදීම
	var currentLevel []string
	for _, tx := range txs {
		currentLevel = append(currentLevel, HashTransaction(tx))
	}

	// 2. තනි Root එකක් ලැබෙන තෙක් Tree එක ඉහළට ගොඩනැගීම
	for len(currentLevel) > 1 {
		var nextLevel []string

		// ඔත්තේ ගණනක් නම් අවසන් hash එක duplicate කිරීම
		if len(currentLevel)%2 != 0 {
			currentLevel = append(currentLevel, currentLevel[len(currentLevel)-1])
		}

		// දෙක බැගින් එකතු කර Hash කිරීම
		for i := 0; i < len(currentLevel); i += 2 {
			combined := currentLevel[i] + currentLevel[i+1]
			hash := sha256.Sum256([]byte(combined))
			nextLevel = append(nextLevel, hex.EncodeToString(hash[:]))
		}

		currentLevel = nextLevel
	}

	return currentLevel[0]
}
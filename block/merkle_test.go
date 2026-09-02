package block

import (
	"testing"
)

func TestMerkleRootDeterministic(t *testing.T) {
	tx1 := Transaction{Sender: "Alice", Recipient: "Bob", Amount: 10}
	tx2 := Transaction{Sender: "Bob", Recipient: "Charlie", Amount: 5}

	txs := []Transaction{tx1, tx2}

	root1 := BuildMerkleRoot(txs)
	root2 := BuildMerkleRoot(txs)

	if root1 == "" {
		t.Errorf("Merkle root should not be empty")
	}

	// එකම transactions සඳහා එකම root hash එක ලැබිය යුතුයි
	if root1 != root2 {
		t.Errorf("Merkle root is not deterministic")
	}

	// Transaction එකක් සුළු වශයෙන් වෙනස් වුවත් Root Hash එක වෙනස් විය යුතුයි
	txsModified := []Transaction{
		{Sender: "Alice", Recipient: "Bob", Amount: 10.01},
		tx2,
	}
	rootModified := BuildMerkleRoot(txsModified)

	if root1 == rootModified {
		t.Errorf("Merkle root should change when a transaction is modified")
	}
}
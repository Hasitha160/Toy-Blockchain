package block

import (
	"strings"
	"testing"
	"time"
)

// 1. එකම දත්ත සහිත Block එකක් කිහිප වරක් Hash කළද ලැබෙන්නේ එකම Hash එකදැයි බැලීම (Deterministic Hashing)
func TestDeterministicHashing(t *testing.T) {
	b := Block{
		Index:     1,
		Timestamp: 1718000000,
		Transactions: []Transaction{
			{Sender: "Alice", Recipient: "Bob", Amount: 50.0},
		},
		PrevHash: "0000000000000000000000000000000000000000000000000000000000000000",
		Nonce:    12345,
	}

	hash1 := b.CalculateHash()
	hash2 := b.CalculateHash()

	if hash1 != hash2 {
		t.Errorf("Expected deterministic hash, but got different values: %s vs %s", hash1, hash2)
	}
}

// 2. දත්තයක සුළු වෙනසක් සිදුවූ විට Hash එක අනිවාර්යයෙන් වෙනස් වේදැයි බැලීම
func TestHashChangesOnDataModification(t *testing.T) {
	b := Block{
		Index:     1,
		Timestamp: 1718000000,
		Transactions: []Transaction{
			{Sender: "Alice", Recipient: "Bob", Amount: 50.0},
		},
		PrevHash: "0000000000000000000000000000000000000000000000000000000000000000",
		Nonce:    100,
	}

	originalHash := b.CalculateHash()

	// Transaction එකක Amount එක වෙනස් කිරීම
	b.Transactions[0].Amount = 100.0
	tamperedHash := b.CalculateHash()

	if originalHash == tamperedHash {
		t.Errorf("Hash did not change after modifying block transaction data")
	}
}

// 3. Genesis Block එක නිවැරදි Index එක සහ Fixed PrevHash එක සහිතව සෑදේදැයි බැලීම
func TestGenesisBlockCreation(t *testing.T) {
	genesis := NewGenesisBlock()

	if genesis.Index != 0 {
		t.Errorf("Expected genesis index 0, got %d", genesis.Index)
	}

	expectedPrevHash := "0000000000000000000000000000000000000000000000000000000000000000"
	if genesis.PrevHash != expectedPrevHash {
		t.Errorf("Expected genesis PrevHash %s, got %s", expectedPrevHash, genesis.PrevHash)
	}

	if genesis.Hash == "" {
		t.Errorf("Genesis block hash should not be empty")
	}
}

func TestConcurrentMiningTarget(t *testing.T) {
	b := Block{
		Index:        1,
		Timestamp:    time.Now().Unix(),
		Transactions: []Transaction{},
		MerkleRoot:   "testroot",
		PrevHash:     "0000abc",
		Nonce:        0,
	}

	difficulty := 3
	b.MineConcurrent(difficulty)

	expectedPrefix := strings.Repeat("0", difficulty)
	if !strings.HasPrefix(b.Hash, expectedPrefix) {
		t.Errorf("Concurrent mining failed to hit difficulty target. Got hash: %s", b.Hash)
	}

	// Nonce එක සමඟ නැවත ගණනය කරන Hash එක Block එකේ Hash එකට සමාන විය යුතුයි
	if b.CalculateHash() != b.Hash {
		t.Errorf("Block hash mismatch after concurrent mining")
	}
}
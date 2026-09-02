package wallet

import (
	"testing"
	"toyblockchain/block"
	"toyblockchain/mempool"
)

func TestEd25519SigningAndVerification(t *testing.T) {
	w, err := NewWallet()
	if err != nil {
		t.Fatalf("Failed to generate wallet: %v", err)
	}

	tx := block.Transaction{
		Sender:    w.Address,
		Recipient: "recipient-public-key-hex",
		Amount:    25.0,
	}
	tx.Signature = w.Sign(tx.HashData())
	tx.ID = tx.CalculateID()

	// Honest verification
	if !VerifySignature(tx.Sender, tx.HashData(), tx.Signature) {
		t.Errorf("Valid signature failed verification")
	}

	// Tampered verification
	tamperedData := []byte("tampered data")
	if VerifySignature(tx.Sender, tamperedData, tx.Signature) {
		t.Errorf("Invalid payload should fail signature verification")
	}
}

func TestMempoolDeDuplication(t *testing.T) {
	mp := mempool.NewMempool()
	tx := block.Transaction{
		Sender:    "alice",
		Recipient: "bob",
		Amount:    10.0,
		Signature: "dummy-sig",
	}
	tx.ID = tx.CalculateID()

	// First addition must succeed
	if added := mp.Add(tx); !added {
		t.Errorf("Expected fresh transaction to be added to mempool")
	}

	// Second addition must be rejected as duplicate
	if added := mp.Add(tx); added {
		t.Errorf("Expected duplicate transaction to be rejected by mempool de-duplication")
	}

	if mp.Size() != 1 {
		t.Errorf("Mempool size should be 1, got %d", mp.Size())
	}
}
package wallet

import (
	"testing"
	"toyblockchain/block"
)

func TestWalletSignatureVerification(t *testing.T) {
	// 1. Wallet එකක් සෑදීම
	w, err := NewWallet()
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	// 2. Transaction එකක් සාදා Sign කිරීම
	tx := block.Transaction{
		Sender:    w.Address,
		Recipient: "Bob",
		Amount:    25.0,
	}
	sig, err := w.Sign(tx.HashData())
	if err != nil {
		t.Fatalf("Failed to sign transaction: %v", err)
	}
	tx.PublicKey = w.PublicKey
	tx.Signature = sig

	// 3. නිවැරදි Signature එක verify වීම පරීක්ෂා කිරීම
	if !VerifySignature(tx.PublicKey, tx.HashData(), tx.Signature) {
		t.Errorf("Signature verification failed for honest transaction")
	}

	// 4. වෙනත් අයෙකු Transaction Amount එක වෙනස් කළහොත් Signature එක Invalid විය යුතුය
	tamperedTx := tx
	tamperedTx.Amount = 100.0
	if VerifySignature(tamperedTx.PublicKey, tamperedTx.HashData(), tamperedTx.Signature) {
		t.Errorf("Signature should fail when transaction payload is tampered")
	}
}
package ledger

import (
	"testing"
	"toyblockchain/block"
	"toyblockchain/wallet"
)

func TestOverspendingRejection(t *testing.T) {
	// Alice සදහා Wallet එකක් සාදා ගැනිම
	aliceWallet, err := wallet.NewWallet()
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	blocks := []block.Block{
		{
			Index: 1,
			Transactions: []block.Transaction{
				{Sender: FaucetAddress, Recipient: aliceWallet.Address, Amount: 100.0},
			},
		},
	}

	l := NewLedger(blocks)

	// Alice සතුව 100ක් තිබියදී 150ක් යැවීමට උත්සාහ කිරීම
	badTx := block.Transaction{
		Sender:    aliceWallet.Address,
		Recipient: "Bob",
		Amount:    150.0,
		PublicKey: aliceWallet.PublicKey,
	}
	sig, err := aliceWallet.Sign(badTx.HashData())
	if err != nil {
		t.Fatalf("Failed to sign transaction: %v", err)
	}
	badTx.Signature = sig

	err = l.ValidateTransaction(badTx)
	if err == nil {
		t.Errorf("Expected overspending transaction to be rejected, but it was accepted")
	}
}
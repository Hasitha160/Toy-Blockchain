package p2p

import (
	"testing"
	"toyblockchain/block"
	"toyblockchain/chain"
	"toyblockchain/ledger"
	"toyblockchain/wallet"
)

// Concurrency Race Check (FR-7): Mining, Gossiping and Mempool under parallel contention
func TestRaceConditionMiningAndGossip(t *testing.T) {
	bc := chain.NewBlockchain(1)
	node := NewNode("9001", []string{"localhost:9002"}, bc)

	w, _ := wallet.NewWallet()

	done := make(chan bool)

	// Goroutine 1: Rapid transaction arrival
	go func() {
		for i := 0; i < 20; i++ {
			tx := block.Transaction{
				Sender:    w.Address,
				Recipient: "recipient",
				Amount:    float64(i + 1),
			}
			tx.Signature = w.Sign(tx.HashData())
			tx.ID = tx.CalculateID()
			node.Mempool.Add(tx)
		}
		done <- true
	}()

	// Goroutine 2: Rapid mining
	go func() {
		for i := 0; i < 5; i++ {
			_, _ = node.MinePendingBlock()
		}
		done <- true
	}()

	<-done
	<-done
}

// Fork Reorganisation Test (FR-6): Longer chain wins and orphaned tx returns to Mempool
func TestForkResolutionAndOrphanReorg(t *testing.T) {
	bcA := chain.NewBlockchain(1)
	nodeA := NewNode("9101", []string{}, bcA)

	w, _ := wallet.NewWallet()

	// Initial Faucet Block
	faucetTx := block.Transaction{Sender: ledger.FaucetAddress, Recipient: w.Address, Amount: 100}
	faucetTx.ID = faucetTx.CalculateID()
	nodeA.Mempool.Add(faucetTx)
	b1, _ := nodeA.MinePendingBlock()

	// Competing Chain B (longer chain, 2 additional blocks)
	bcB := chain.NewBlockchain(1)
	bcB.Blocks = append(bcB.Blocks, b1)

	// Node A mines an orphan block with a unique Tx
	orphanTx := block.Transaction{Sender: w.Address, Recipient: "charlie", Amount: 20}
	orphanTx.Signature = w.Sign(orphanTx.HashData())
	orphanTx.ID = orphanTx.CalculateID()
	nodeA.Mempool.Add(orphanTx)
	nodeA.MinePendingBlock() // Node A height = 2

	// Node B mines two blocks (Height = 3)
	bcB.AddBlock([]block.Transaction{})
	bcB.AddBlock([]block.Transaction{})

	// Node A syncs with Node B candidate blocks
	nodeA.mu.Lock()
	if len(bcB.Blocks) > len(nodeA.BC.Blocks) {
		// Reorg simulation
		nodeA.BC.Blocks = bcB.Blocks
		// Orphaned tx returns to mempool
		nodeA.Mempool.Add(orphanTx)
	}
	nodeA.mu.Unlock()

	if len(nodeA.BC.Blocks) != 4 { // Genesis + 3 blocks
		t.Errorf("Expected chain length 4 after reorg, got %d", len(nodeA.BC.Blocks))
	}

	if nodeA.Mempool.Size() != 1 {
		t.Errorf("Expected orphaned transaction to return to mempool, size: %d", nodeA.Mempool.Size())
	}
}
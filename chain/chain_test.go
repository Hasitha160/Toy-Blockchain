package chain

import (
	"testing"
	"time"
	"toyblockchain/block"
)

func TestDifficultyRetargetingIncrease(t *testing.T) {
	bc := NewBlockchain(2)

	// Block #1 සිට #5 දක්වා කෘතිමව වේගවත් timestamps සහිතව එකතු කිරීම (Actual Time = 2 seconds)
	baseTime := time.Now().Unix()
	for i := 1; i <= 5; i++ {
		b := block.Block{
			Index:        i,
			Timestamp:    baseTime + int64(i*0), // 0 seconds per block (extremely fast)
			Transactions: []block.Transaction{},
			PrevHash:     bc.GetLatestBlock().Hash,
		}
		b.Mine(bc.Difficulty)
		bc.Blocks = append(bc.Blocks, b)
	}

	initialDifficulty := bc.Difficulty // 2
	newDifficulty := bc.AdjustDifficulty()

	// කාලය ඉතා අඩු බැවින් Difficulty අගය 2 සිට 3 දක්වා වැඩි විය යුතුය
	if newDifficulty != initialDifficulty+1 {
		t.Errorf("Expected difficulty to increase to %d, got %d", initialDifficulty+1, newDifficulty)
	}
}

func TestDifficultyRetargetingDecrease(t *testing.T) {
	bc := NewBlockchain(3)

	// Block #1 සිට #5 දක්වා කෘතිමව ඉතා ප්‍රමාද timestamps සහිතව එකතු කිරීම (Actual Time = 100 seconds)
	baseTime := time.Now().Unix()
	for i := 1; i <= 5; i++ {
		b := block.Block{
			Index:        i,
			Timestamp:    baseTime + int64(i*20), // 20 seconds per block (too slow)
			Transactions: []block.Transaction{},
			PrevHash:     bc.GetLatestBlock().Hash,
		}
		b.Mine(bc.Difficulty)
		bc.Blocks = append(bc.Blocks, b)
	}

	initialDifficulty := bc.Difficulty // 3
	newDifficulty := bc.AdjustDifficulty()

	// කාලය වැඩි බැවින් Difficulty අගය 3 සිට 2 දක්වා අඩු විය යුතුය
	if newDifficulty != initialDifficulty-1 {
		t.Errorf("Expected difficulty to decrease to %d, got %d", initialDifficulty-1, newDifficulty)
	}
}

func TestForkResolutionLongestChainWins(t *testing.T) {
	// Node A හි ප්‍රධාන blockchain එක (Genesis + 2 blocks = දිග 3)
	bcA := NewBlockchain(1)
	bcA.AddBlock([]block.Transaction{{Sender: "Alice", Recipient: "Bob", Amount: 10}})
	bcA.AddBlock([]block.Transaction{{Sender: "Bob", Recipient: "Charlie", Amount: 5}})

	// Node B හි blockchain එක (Genesis + 3 blocks = දිග 4, දිගින් වැඩි chain එක)
	bcB := NewBlockchain(1)
	bcB.AddBlock([]block.Transaction{{Sender: "Alice", Recipient: "Dave", Amount: 15}})
	bcB.AddBlock([]block.Transaction{{Sender: "Dave", Recipient: "Eve", Amount: 7}})
	bcB.AddBlock([]block.Transaction{{Sender: "Eve", Recipient: "Frank", Amount: 2}})

	// Node A හට Node B ගේ දිගු chain එක ලැබුණු විට Fork එක විසඳීම
	resolved := bcA.ResolveFork(bcB.Blocks)

	if !resolved {
		t.Fatalf("Expected fork to resolve in favor of longer valid chain")
	}

	if len(bcA.Blocks) != 4 {
		t.Errorf("Expected chain length to be updated to 4, got %d", len(bcA.Blocks))
	}

	if bcA.GetLatestBlock().Hash != bcB.GetLatestBlock().Hash {
		t.Errorf("Tip of chain A does not match tip of chain B after resolution")
	}
}

func TestForkResolutionRejectsInvalidLongerChain(t *testing.T) {
	bcA := NewBlockchain(1)
	bcA.AddBlock([]block.Transaction{{Sender: "Alice", Recipient: "Bob", Amount: 10}})

	// දිගින් වැඩි නමුත් හිතාමතා tamper කළ (Invalid) chain එකක්
	bcTampered := NewBlockchain(1)
	bcTampered.AddBlock([]block.Transaction{{Sender: "Alice", Recipient: "Dave", Amount: 15}})
	bcTampered.AddBlock([]block.Transaction{{Sender: "Dave", Recipient: "Eve", Amount: 7}})
	bcTampered.Blocks[2].Transactions[0].Amount = 9999.0 // Tamper

	// දිගින් වැඩි වුවත් Invalid බැවින් ප්‍රතික්ෂේප විය යුතුය
	resolved := bcA.ResolveFork(bcTampered.Blocks)

	if resolved {
		t.Errorf("Fork resolution accepted an invalid tampered longer chain")
	}
}
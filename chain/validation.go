package chain

import (
	"fmt"
	"strings"
)

// ValidateChain මඟින් සම්පූර්ණ chain එකේ integrity එක පරීක්ෂා කරයි
// කිසියම් block එකක් invalid නම් (false, blockIndex, error message) ලබාදෙයි
func (bc *Blockchain) ValidateChain() (bool, int, error) {
	target := strings.Repeat("0", bc.Difficulty)

	for i := 0; i < len(bc.Blocks); i++ {
		currentBlock := bc.Blocks[i]

		// 1. Genesis Block එක check කිරීම
		if i == 0 {
			expectedGenesisPrevHash := "0000000000000000000000000000000000000000000000000000000000000000"
			if currentBlock.PrevHash != expectedGenesisPrevHash {
				return false, 0, fmt.Errorf("genesis block prev_hash is corrupted")
			}
			if currentBlock.Hash != currentBlock.CalculateHash() {
				return false, 0, fmt.Errorf("genesis block hash does not match computed hash")
			}
			continue
		}

		prevBlock := bc.Blocks[i-1]

		// 2. Hash integrity check: Stored hash == Calculated hash
		if currentBlock.Hash != currentBlock.CalculateHash() {
			return false, currentBlock.Index, fmt.Errorf("block #%d hash mismatch (tampered data)", currentBlock.Index)
		}

		// 3. Link check: Current block PrevHash == Previous block Hash
		if currentBlock.PrevHash != prevBlock.Hash {
			return false, currentBlock.Index, fmt.Errorf("block #%d prev_hash link is broken", currentBlock.Index)
		}

		// 4. Proof-of-Work check: Hash meets difficulty target
		if !strings.HasPrefix(currentBlock.Hash, target) {
			return false, currentBlock.Index, fmt.Errorf("block #%d does not satisfy proof-of-work target", currentBlock.Index)
		}

		// 5. Index sequence check
		if currentBlock.Index != prevBlock.Index+1 {
			return false, currentBlock.Index, fmt.Errorf("block #%d index sequence is invalid", currentBlock.Index)
		}
	}

	return true, -1, nil
}
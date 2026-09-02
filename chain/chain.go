package chain

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
	"toyblockchain/block"
)

const (
	AdjustmentInterval = 5 // සෑම Blocks 5කට වරක් Difficulty එක මනිනු ලැබේ
	TargetBlockTime    = 5 // තත්පර 5ක් තුළ එක් block එකක් mine වීමට අපේක්ෂා කෙරේ (Seconds)
)

type Blockchain struct {
	Blocks     []block.Block `json:"blocks"`
	Difficulty int           `json:"difficulty"`
}

func NewBlockchain(difficulty int) *Blockchain {
	genesis := block.NewGenesisBlock()
	return &Blockchain{
		Blocks:     []block.Block{genesis},
		Difficulty: difficulty,
	}
}

func (bc *Blockchain) GetLatestBlock() block.Block {
	return bc.Blocks[len(bc.Blocks)-1]
}

// AdjustDifficulty: Bitcoin Retargeting Algorithm එකට සමානව difficulty අගය වෙනස් කිරීම
func (bc *Blockchain) AdjustDifficulty() int {
	latestBlock := bc.GetLatestBlock()

	// Blocks ගණන AdjustmentInterval ගුණාකාරයක් නොවේ නම් හෝ Genesis block නම් පවතින difficulty එකම පවත්වා ගනී
	if latestBlock.Index == 0 || latestBlock.Index%AdjustmentInterval != 0 {
		return bc.Difficulty
	}

	// පෙර interval එකේ ආරම්භක block එක ලබාගැනීම
	prevAdjustmentBlock := bc.Blocks[latestBlock.Index-AdjustmentInterval]
	actualTime := latestBlock.Timestamp - prevAdjustmentBlock.Timestamp
	expectedTime := int64(AdjustmentInterval * TargetBlockTime)

	fmt.Printf("\n[Difficulty Retargeting at Block #%d]\n", latestBlock.Index)
	fmt.Printf("  Actual Time Taken   : %d seconds\n", actualTime)
	fmt.Printf("  Expected Time Range : %d seconds\n", expectedTime)

	// ඉතා වේගයෙන් mine වී ඇත්නම් difficulty වැඩි කරයි
	if actualTime < expectedTime/2 {
		bc.Difficulty++
		fmt.Printf("  Mining too fast! Difficulty INCREASED to: %d\n\n", bc.Difficulty)
	} else if actualTime > expectedTime*2 { // ඉතා ප්‍රමාද වී ඇත්නම් difficulty අඩු කරයි
		if bc.Difficulty > 1 {
			bc.Difficulty--
			fmt.Printf("  Mining too slow! Difficulty DECREASED to: %d\n\n", bc.Difficulty)
		}
	} else {
		fmt.Printf("  Mining pace normal. Difficulty MAINTAINED at: %d\n\n", bc.Difficulty)
	}

	return bc.Difficulty
}

func (bc *Blockchain) AddBlock(txs []block.Transaction) block.Block {
	// 1. Difficulty Retargeting පරීක්ෂා කිරීම
	bc.AdjustDifficulty()

	prevBlock := bc.GetLatestBlock()
	newBlock := block.Block{
		Index:        prevBlock.Index + 1,
		Timestamp:    time.Now().Unix(),
		Transactions: txs,
		MerkleRoot:   block.BuildMerkleRoot(txs),
		PrevHash:     prevBlock.Hash,
		Nonce:        0,
	}

	newBlock.Mine(bc.Difficulty)
	bc.Blocks = append(bc.Blocks, newBlock)
	return newBlock
}

func (bc *Blockchain) SaveToFile(filename string) error {
	data, err := json.MarshalIndent(bc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func LoadFromFile(filename string) (*Blockchain, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var bc Blockchain
	if err := json.Unmarshal(data, &bc); err != nil {
		return nil, err
	}
	return &bc, nil
}

// ResolveFork: ලැබෙන නව chain එක දිගින් වැඩි නම් සහ සම්පූර්ණයෙන්ම valid නම්
// පවතින chain එක අලුත් chain එකෙන් replace කරයි.
func (bc *Blockchain) ResolveFork(candidateBlocks []block.Block) bool {
	// 1. ලැබුණු chain එක පවතින chain එකට වඩා දිගින් වැඩි විය යුතුය
	if len(candidateBlocks) <= len(bc.Blocks) {
		return false
	}

	// 2. Genesis Block එක සමානදැයි තහවුරු කිරීම
	if candidateBlocks[0].Hash != bc.Blocks[0].Hash {
		return false
	}

	// 3. ලැබුණු chain එකේ සියලු blocks සහ links වලංගුදැයි පරීක්ෂා කිරීම
	candidateChain := Blockchain{
		Blocks:     candidateBlocks,
		Difficulty: bc.Difficulty,
	}

	isValid, _, err := candidateChain.ValidateChain()
	if !isValid || err != nil {
		return false
	}

	// 4. සියල්ල නිවැරදි නම් නව දිගු chain එක ප්‍රධාන chain එක ලෙස භාරගැනීම
	bc.Blocks = candidateBlocks
	return true
}
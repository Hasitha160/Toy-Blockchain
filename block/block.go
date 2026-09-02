package block

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"
)

type Block struct {
	Index        int           `json:"index"`
	Timestamp    int64         `json:"timestamp"`
	Transactions []Transaction `json:"transactions"`
	MerkleRoot   string        `json:"merkle_root"`
	PrevHash     string        `json:"prev_hash"`
	Hash         string        `json:"hash"`
	Nonce        int           `json:"nonce"`
}

func (b *Block) CalculateHashWithNonce(nonce int) string {
	b.MerkleRoot = BuildMerkleRoot(b.Transactions)
	record := fmt.Sprintf("%d%d%s%s%d", b.Index, b.Timestamp, b.MerkleRoot, b.PrevHash, nonce)
	h := sha256.New()
	h.Write([]byte(record))
	return hex.EncodeToString(h.Sum(nil))
}

func (b *Block) CalculateHash() string {
	return b.CalculateHashWithNonce(b.Nonce)
}

// MineResult struct එක මඟින් සාර්ථක වූ worker ගේ ප්‍රතිඵලය Channel එකට යවයි
type MineResult struct {
	Nonce int
	Hash  string
}

// MineConcurrent: Goroutines කිහිපයක් භාවිතයෙන් Parallel Mining සිදු කිරීම
func (b *Block) MineConcurrent(difficulty int) {
	target := strings.Repeat("0", difficulty)
	numWorkers := runtime.NumCPU() // පරිගණකයේ ඇති CPU cores ගණන ලබාගනී

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	resultChan := make(chan MineResult, 1)
	var wg sync.WaitGroup

	for workerID := 0; workerID < numWorkers; workerID++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			nonce := id

			for {
				select {
				case <-ctx.Done():
					// වෙනත් worker කෙනෙකු hash එක සොයාගෙන ඇති බැවින් loop එක නවත්වයි
					return
				default:
					hash := b.CalculateHashWithNonce(nonce)
					if strings.HasPrefix(hash, target) {
						select {
						case resultChan <- MineResult{Nonce: nonce, Hash: hash}:
							cancel() // අනිත් workers ලාව නවත්වයි
						default:
						}
						return
					}
					// ඊළඟ nonce එකට පනියි (worker count එක අනුව)
					nonce += numWorkers
				}
			}
		}(workerID)
	}

	// ජයග්‍රාහී Worker ගේ ප්‍රතිඵලය ලබාගැනීම
	res := <-resultChan
	b.Nonce = res.Nonce
	b.Hash = res.Hash

	wg.Wait()
}

func (b *Block) MineBlock(difficulty int) time.Duration {
	startTime := time.Now()
	b.MineConcurrent(difficulty)
	return time.Since(startTime)
}

func (b *Block) Mine(difficulty int) {
	b.MineConcurrent(difficulty)
}

func NewGenesisBlock() Block {
	b := Block{
		Index:        0,
		Timestamp:    time.Now().Unix(),
		Transactions: []Transaction{},
		MerkleRoot:   "",
		PrevHash:     "0000000000000000000000000000000000000000000000000000000000000000",
		Nonce:        0,
	}
	b.Hash = b.CalculateHash()
	return b
}
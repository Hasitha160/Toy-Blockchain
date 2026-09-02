package mempool

import (
	"sync"
	"toyblockchain/block"
)

type Mempool struct {
	mu      sync.RWMutex
	txs     map[string]block.Transaction
	seenTxs map[string]bool // De-duplication tracking
}

func NewMempool() *Mempool {
	return &Mempool{
		txs:     make(map[string]block.Transaction),
		seenTxs: make(map[string]bool),
	}
}

// Add attempts to add a transaction. Returns true if it is newly added, false if already seen/duplicate.
func (mp *Mempool) Add(tx block.Transaction) bool {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	if tx.ID == "" {
		tx.ID = tx.CalculateID()
	}

	// De-duplication check: දැනටමත් දුටු එකක් නම් ප්‍රතික්ෂේප කරයි
	if mp.seenTxs[tx.ID] {
		return false
	}

	mp.seenTxs[tx.ID] = true
	mp.txs[tx.ID] = tx
	return true
}

// GetAll returns a slice of all current pending transactions
func (mp *Mempool) GetAll() []block.Transaction {
	mp.mu.RLock()
	defer mp.mu.RUnlock()

	list := make([]block.Transaction, 0, len(mp.txs))
	for _, tx := range mp.txs {
		list = append(list, tx)
	}
	return list
}

// Remove removes transactions that were included in a newly accepted block (FR-9)
func (mp *Mempool) Remove(txs []block.Transaction) {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	for _, tx := range txs {
		delete(mp.txs, tx.ID)
		delete(mp.seenTxs, tx.ID)
	}
}

// Size returns the count of active pending transactions
func (mp *Mempool) Size() int {
	mp.mu.RLock()
	defer mp.mu.RUnlock()
	return len(mp.txs)
}
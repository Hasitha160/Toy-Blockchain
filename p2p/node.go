package p2p

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"toyblockchain/block"
	"toyblockchain/chain"
	"toyblockchain/ledger"
	"toyblockchain/mempool"
)

type Node struct {
	mu         sync.RWMutex
	Port       string
	Peers      map[string]bool
	BC         *chain.Blockchain
	Mempool    *mempool.Mempool
	seenBlocks map[string]bool
}

func NewNode(port string, initialPeers []string, bc *chain.Blockchain) *Node {
	peersMap := make(map[string]bool)
	for _, p := range initialPeers {
		if p != "" {
			peersMap[p] = true
		}
	}

	return &Node{
		Port:       port,
		Peers:      peersMap,
		BC:         bc,
		Mempool:    mempool.NewMempool(),
		seenBlocks: make(map[string]bool),
	}
}

func (n *Node) StartServer() {
	mux := http.NewServeMux()

	// Gossip Endpoints
	mux.HandleFunc("/tx/new", n.handleNewTx)
	mux.HandleFunc("/block/new", n.handleNewBlock)

	// Sync & Introspection Endpoints
	mux.HandleFunc("/height", n.handleHeight)
	mux.HandleFunc("/blocks", n.handleBlocks)
	mux.HandleFunc("/peers", n.handlePeers)
	mux.HandleFunc("/pool", n.handlePool)
	mux.HandleFunc("/balances", n.handleBalances)

	server := &http.Server{
		Addr:    ":" + n.Port,
		Handler: mux,
	}

	log.Printf("[Node %s] Listening on http://localhost:%s\n", n.Port, n.Port)
	_ = server.ListenAndServe()
}

// ---------------- GOSSIP & REORG HANDLERS ----------------

// FR-2, FR-3: Transaction Gossip with De-duplication
func (n *Node) handleNewTx(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var tx block.Transaction
	if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	n.mu.Lock()
	l := ledger.NewLedger(n.BC.Blocks)
	if err := l.ValidateTransaction(tx); err != nil {
		n.mu.Unlock()
		http.Error(w, fmt.Sprintf("Rejected: %v", err), http.StatusBadRequest)
		return
	}

	isNew := n.Mempool.Add(tx)
	n.mu.Unlock()

	if isNew {
		log.Printf("[Node %s] Accepted new Tx: %s from %s", n.Port, tx.ID, tx.Sender)
		go n.BroadcastTx(tx)
		w.WriteHeader(http.StatusCreated)
	} else {
		w.WriteHeader(http.StatusOK) // Duplicate, gracefully ignore
	}
}

// FR-4, FR-6: Block Gossip, Validation & Reorganisation
func (n *Node) handleNewBlock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var b block.Block
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	n.mu.Lock()
	if n.seenBlocks[b.Hash] {
		n.mu.Unlock()
		w.WriteHeader(http.StatusOK)
		return
	}
	n.seenBlocks[b.Hash] = true

	latest := n.BC.GetLatestBlock()

	// 1. Direct Chain Extension
	if b.PrevHash == latest.Hash && b.Index == latest.Index+1 {
		if b.Hash == b.CalculateHash() {
			n.BC.Blocks = append(n.BC.Blocks, b)
			n.Mempool.Remove(b.Transactions)
			log.Printf("[Node %s] Appended Block #%d [Hash: %s]", n.Port, b.Index, b.Hash[:10])
			n.mu.Unlock()

			go n.BroadcastBlock(b)
			w.WriteHeader(http.StatusCreated)
			return
		}
	}
	n.mu.Unlock()

	// 2. Competing Block or Higher Height: Trigger Sync / Fork Resolution
	go n.SyncWithNetwork()
	w.WriteHeader(http.StatusAccepted)
}

// ---------------- INTROSPECTION ENDPOINTS (FR-8) ----------------

func (n *Node) handleHeight(w http.ResponseWriter, r *http.Request) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	latest := n.BC.GetLatestBlock()
	json.NewEncoder(w).Encode(map[string]interface{}{
		"height": latest.Index,
		"hash":   latest.Hash,
	})
}

func (n *Node) handleBlocks(w http.ResponseWriter, r *http.Request) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(n.BC.Blocks)
}

func (n *Node) handlePeers(w http.ResponseWriter, r *http.Request) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	var peerList []string
	for p := range n.Peers {
		peerList = append(peerList, p)
	}
	json.NewEncoder(w).Encode(peerList)
}

func (n *Node) handlePool(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]interface{}{
		"size":         n.Mempool.Size(),
		"transactions": n.Mempool.GetAll(),
	})
}

func (n *Node) handleBalances(w http.ResponseWriter, r *http.Request) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	l := ledger.NewLedger(n.BC.Blocks)
	json.NewEncoder(w).Encode(l.Balances)
}

// ---------------- BROADCAST & SYNC ENGINE (FR-3, FR-4, FR-5, FR-6) ----------------

func (n *Node) BroadcastTx(tx block.Transaction) {
	data, _ := json.Marshal(tx)
	n.mu.RLock()
	peers := n.getPeerList()
	n.mu.RUnlock()

	for _, p := range peers {
		go func(addr string) {
			_, _ = http.Post("http://"+addr+"/tx/new", "application/json", bytes.NewBuffer(data))
		}(p)
	}
}

func (n *Node) BroadcastBlock(b block.Block) {
	data, _ := json.Marshal(b)
	n.mu.RLock()
	peers := n.getPeerList()
	n.mu.RUnlock()

	for _, p := range peers {
		go func(addr string) {
			_, _ = http.Post("http://"+addr+"/block/new", "application/json", bytes.NewBuffer(data))
		}(p)
	}
}

func (n *Node) getPeerList() []string {
	var list []string
	for p := range n.Peers {
		list = append(list, p)
	}
	return list
}

// SyncWithNetwork contacts peers, validates longer chains, and executes fork reorgs (FR-5, FR-6)
func (n *Node) SyncWithNetwork() {
	n.mu.RLock()
	peers := n.getPeerList()
	n.mu.RUnlock()

	for _, peer := range peers {
		resp, err := http.Get("http://" + peer + "/blocks")
		if err != nil {
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var candidateBlocks []block.Block
		if err := json.Unmarshal(body, &candidateBlocks); err != nil {
			continue
		}

		n.mu.Lock()
		// Check if candidate chain is longer and valid
		if len(candidateBlocks) > len(n.BC.Blocks) {
			tempBC := chain.Blockchain{Blocks: candidateBlocks, Difficulty: n.BC.Difficulty}
			if valid, _, _ := tempBC.ValidateChain(); valid {
				log.Printf("[Node %s] REORG: Switching from height %d to longer chain height %d from peer %s",
					n.Port, len(n.BC.Blocks)-1, len(candidateBlocks)-1, peer)

				// Identify Orphaned Blocks to return transactions to Mempool (FR-6)
				orphanedMap := make(map[string]bool)
				for _, newB := range candidateBlocks {
					for _, tx := range newB.Transactions {
						orphanedMap[tx.ID] = true
					}
				}

				for _, oldB := range n.BC.Blocks {
					for _, tx := range oldB.Transactions {
						if !orphanedMap[tx.ID] && tx.Sender != ledger.FaucetAddress {
							// Return back to mempool if not included in the winning chain
							n.Mempool.Add(tx)
							log.Printf("[Node %s] Returned orphaned tx %s back to Mempool", n.Port, tx.ID)
						}
					}
				}

				// Switch to winning chain
				n.BC.Blocks = candidateBlocks
			}
		}
		n.mu.Unlock()
	}
}

// MinePendingBlock mines transactions currently sitting in Mempool and broadcasts the block
func (n *Node) MinePendingBlock() (block.Block, error) {
	n.mu.Lock()
	txs := n.Mempool.GetAll()
	minedBlock := n.BC.AddBlock(txs)
	n.Mempool.Remove(txs)
	n.seenBlocks[minedBlock.Hash] = true
	n.mu.Unlock()

	go n.BroadcastBlock(minedBlock)
	return minedBlock, nil
}
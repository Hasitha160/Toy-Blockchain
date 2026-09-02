package p2p

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"toyblockchain/block"
	"toyblockchain/chain"
)

type Node struct {
	Port   string
	Peers  []string
	BC     *chain.Blockchain
	DBFile string
	mu     sync.Mutex
}

func NewNode(port string, peers []string, bc *chain.Blockchain, dbFile string) *Node {
	return &Node{
		Port:   port,
		Peers:  peers,
		BC:     bc,
		DBFile: dbFile,
	}
}

// HTTP Server එක ආරම්භ කිරීම
func (n *Node) StartServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/blocks", n.handleBlocks)
	mux.HandleFunc("/block/new", n.handleNewBlock)

	fmt.Printf("Node running on http://localhost:%s\n", n.Port)
	_ = http.ListenAndServe(":"+n.Port, mux)
}

// 1. තමන්ගේ සම්පූර්ණ Chain එක අනිත් අයට ලබාදීම (Sync සඳහා)
func (n *Node) handleBlocks(w http.ResponseWriter, r *http.Request) {
	n.mu.Lock()
	defer n.mu.Unlock()
	json.NewEncoder(w).Encode(n.BC.Blocks)
}

// 2. වෙනත් Node එකකින් አලුතින් Mine කර එවූ Block එකක් භාරගැනීම
func (n *Node) handleNewBlock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var newBlock block.Block
	if err := json.NewDecoder(r.Body).Decode(&newBlock); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	n.mu.Lock()
	defer n.mu.Unlock()

	latestBlock := n.BC.GetLatestBlock()
	// Block එකේ PrevHash එක ගැලපෙනවාද සහ Index එක නිවැරදිදැයි බැලීම
	if newBlock.PrevHash == latestBlock.Hash && newBlock.Index == latestBlock.Index+1 {
		if newBlock.Hash == newBlock.CalculateHash() {
			n.BC.Blocks = append(n.BC.Blocks, newBlock)
			if n.DBFile != "" {
				_ = n.BC.SaveToFile(n.DBFile)
			}
			fmt.Printf("\n[Node %s] Received & Accepted new Block #%d\n", n.Port, newBlock.Index)
			w.WriteHeader(http.StatusCreated)
			return
		}
	}

	// PrevHash නොගැලපේ නම් (Chain එක පසුපසින් නම්) Peers ලාගෙන් Full Chain එක ඉල්ලා sync කරගැනීම
	go n.SyncChain()
	w.WriteHeader(http.StatusAccepted)
}

// BroadcastBlock: තමන් අලුත් Block එකක් mine කළ විට සියලු Peers ලාට යැවීම
func (n *Node) BroadcastBlock(b block.Block) {
	data, _ := json.Marshal(b)
	for _, peer := range n.Peers {
		go func(peerAddr string) {
			_, _ = http.Post("http://"+peerAddr+"/block/new", "application/json", bytes.NewBuffer(data))
		}(peer)
	}
}

// SyncChain: වෙනත් Nodes වල ඇති දිගු Chain එකක් තමන්ගේ කරගැනීම (Consensus)
func (n *Node) SyncChain() {
	n.mu.Lock()
	defer n.mu.Unlock()

	for _, peer := range n.Peers {
		resp, err := http.Get("http://" + peer + "/blocks")
		if err != nil {
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var receivedBlocks []block.Block
		if err := json.Unmarshal(body, &receivedBlocks); err == nil {
			// Longest Chain Rule: ලැබුණු chain එක දිගින් වැඩි නම් පමණක් replace කරයි
			if len(receivedBlocks) > len(n.BC.Blocks) {
				tempBC := chain.Blockchain{Blocks: receivedBlocks, Difficulty: n.BC.Difficulty}
				if isValid, _, _ := tempBC.ValidateChain(); isValid {
					n.BC.Blocks = receivedBlocks
					if n.DBFile != "" {
						_ = n.BC.SaveToFile(n.DBFile)
					}
					fmt.Printf("\n[Node %s] Synced to longer valid chain (Length: %d)\n", n.Port, len(n.BC.Blocks))
				}
			}
		}
	}
}
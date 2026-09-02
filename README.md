# ⛓️ Toy Blockchain (Go / Golang)

A modular, production-inspired toy blockchain implementation written in **Go (Golang)**. This project demonstrates core distributed ledger concepts including Proof-of-Work (PoW) consensus, ECDSA digital signatures, Merkle trees, multi-core parallel mining, dynamic difficulty retargeting, P2P network gossip, and fork resolution (longest-chain rule).

---

## ✨ Features

- 🔑 **ECDSA Digital Signatures (`wallet/`):** Public/Private Key pairs (P-256 curve) for authenticating transactions and preventing forgery.
- 🌳 **Merkle Tree Hashing (`block/merkle.go`):** Efficient transaction integrity verification using binary Merkle Root calculation.
- ⚡ **Multi-Core Concurrent Mining (`block/block.go`):** Parallel Proof-of-Work mining across all available CPU cores using Go Goroutines and Channels.
- 📈 **Dynamic Difficulty Retargeting (`chain/chain.go`):** Bitcoin-style difficulty adjustment based on target block creation intervals.
- 🌐 **Peer-to-Peer Networking (`p2p/`):** HTTP-based P2P Gossip protocol for block propagation and node synchronization.
- 🔀 **Fork Resolution & Consensus (`chain/chain.go`):** Longest-Chain Rule implementation that validates and resolves chain splits.
- 💰 **Ledger & Account Management (`ledger/`):** Double-spending and overspending protection with account balance computation.
- ⚙️ **Stack-Based Virtual Machine (`vm/`):** Mini execution engine for executing smart contract bytecodes (`PUSH`, `ADD`, `SUB`, `EQUAL`, `STORE`, `LOAD`).
- 💻 **Interactive CLI (`cli/`):** Command Line Interface to interact with the node.

---

## 🛠️ Project Structure

```text
toy-blockchain/
├── block/             # Block structure, Merkle Tree, and Multi-core Mining
├── chain/             # Blockchain management, Difficulty Retargeting, Validation, and Fork Resolution
├── cli/               # Interactive Command-Line Interface
├── ledger/            # Account balances and transaction validation logic
├── p2p/               # HTTP P2P Node server, Gossip broadcasting, and Syncing
├── vm/                # Stack-based Virtual Machine for mini smart contracts
├── wallet/            # ECDSA Key pair generation, Signing, and Signature Verification
├── blockchain_data.json # Persistent blockchain database
├── main.go            # Application entry point
└── go.mod             # Go module definition
```

---

## 🚀 Getting Started

### Prerequisites

- [Go (Golang)](https://golang.org/doc/install) 1.20 or higher.

### Running Unit Tests

To run all unit tests across all packages:

```bash
go test ./... -v
```

---

## 💻 Running Nodes in P2P Mode

You can run multiple nodes connected in a P2P network.

### Node 1 (Port 8001):
```bash
go run main.go -port 8001 -peer localhost:8002
```

### Node 2 (Port 8002):
```bash
go run main.go -port 8002 -peer localhost:8001
```

---

## 📄 License

This project is open source and available under the [MIT License](LICENSE).

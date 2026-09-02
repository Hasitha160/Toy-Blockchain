package cli

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
	"toyblockchain/block"
	"toyblockchain/chain"
	"toyblockchain/ledger"
	"toyblockchain/p2p"
)

const DefaultDifficulty = 3

type CLI struct {
	bc          *chain.Blockchain
	pendingPool []block.Transaction
	reader      *bufio.Reader
	node        *p2p.Node
	dbFile      string
}

func (cli *CLI) Run() {
	port := flag.String("port", "8001", "Port to run the node on")
	peer := flag.String("peer", "", "Comma-separated peer addresses (e.g., localhost:8002)")
	flag.Parse()

	cli.dbFile = fmt.Sprintf("blockchain_%s.json", *port)
	cli.reader = bufio.NewReader(os.Stdin)

	// Load or Create Chain
	bc, err := chain.LoadFromFile(cli.dbFile)
	if err != nil {
		cli.bc = chain.NewBlockchain(DefaultDifficulty)
		_ = cli.bc.SaveToFile(cli.dbFile)
	} else {
		cli.bc = bc
	}
	cli.pendingPool = []block.Transaction{}

	// Peer list සැකසීම
	var peers []string
	if *peer != "" {
		peers = strings.Split(*peer, ",")
	}

	// P2P Node එක සාදා Background එකේ Server එක start කිරීම
	cli.node = p2p.NewNode(*port, peers, cli.bc, cli.dbFile)
	go cli.node.StartServer()

	// Initial Sync: වෙනත් nodes වල chain එකක් ඇත්නම් sync කරගැනීම
	if len(peers) > 0 {
		go func() {
			time.Sleep(1 * time.Second)
			cli.node.SyncChain()
		}()
	}

	cli.menuLoop()
}

func (cli *CLI) menuLoop() {
	for {
		fmt.Printf("\n========== TOY BLOCKCHAIN (Port: %s) ==========\n", cli.node.Port)
		fmt.Println("1. Add Transaction")
		fmt.Println("2. Mine Block & Broadcast")
		fmt.Println("3. Show Blockchain")
		fmt.Println("4. Show Balances")
		fmt.Println("5. Validate Blockchain")
		fmt.Println("6. Sync with Network")
		fmt.Println("7. Exit")
		fmt.Print("\nEnter choice (1-7): ")

		choiceStr, _ := cli.reader.ReadString('\n')
		choice := strings.TrimSpace(choiceStr)

		switch choice {
		case "1":
			cli.addTransaction()
		case "2":
			cli.mineBlockAndBroadcast()
		case "3":
			cli.showBlockchain()
		case "4":
			cli.showBalances()
		case "5":
			cli.validateBlockchain()
		case "6":
			cli.node.SyncChain()
		case "7":
			fmt.Println("Exiting... Goodbye!")
			return
		default:
			fmt.Println("Invalid option. Please choose between 1 and 7.")
		}
	}
}

func (cli *CLI) addTransaction() {
	fmt.Println("\n--- Add New Transaction ---")
	fmt.Print("Enter Sender (or FAUCET for new coins): ")
	sender, _ := cli.reader.ReadString('\n')
	sender = strings.TrimSpace(sender)

	fmt.Print("Enter Recipient: ")
	recipient, _ := cli.reader.ReadString('\n')
	recipient = strings.TrimSpace(recipient)

	fmt.Print("Enter Amount: ")
	amountStr, _ := cli.reader.ReadString('\n')
	amountStr = strings.TrimSpace(amountStr)
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil || amount <= 0 {
		fmt.Println("Error: Invalid amount entered.")
		return
	}

	tx := block.Transaction{Sender: sender, Recipient: recipient, Amount: amount}
	l := ledger.NewLedger(cli.bc.Blocks)
	if err := l.ValidateTransaction(tx); err != nil {
		fmt.Printf("Transaction Rejected: %v\n", err)
		return
	}

	cli.pendingPool = append(cli.pendingPool, tx)
	fmt.Println("Transaction added to Pending Pool!")
}

func (cli *CLI) mineBlockAndBroadcast() {
	if len(cli.pendingPool) == 0 {
		fmt.Println("No pending transactions to mine!")
		return
	}

	fmt.Printf("Mining a new block with %d transaction(s)...\n", len(cli.pendingPool))
	minedBlock := cli.bc.AddBlock(cli.pendingPool)
	_ = cli.bc.SaveToFile(cli.dbFile)

	// Block එක අනිත් peers ලාට Broadcast කිරීම (P2P Gossip)
	cli.node.BroadcastBlock(minedBlock)

	cli.pendingPool = []block.Transaction{}
	fmt.Println("Block mined and broadcasted to network successfully!")
}

func (cli *CLI) showBlockchain() {
	fmt.Println("\n--- Full Blockchain ---")
	for _, b := range cli.bc.Blocks {
		fmt.Printf("\n[Block #%d] Hash: %s | Prev: %s\n", b.Index, b.Hash, b.PrevHash)
		for _, tx := range b.Transactions {
			fmt.Printf("  - %s -> %s : %.2f\n", tx.Sender, tx.Recipient, tx.Amount)
		}
	}
}

func (cli *CLI) showBalances() {
	fmt.Println("\n--- Account Balances ---")
	l := ledger.NewLedger(cli.bc.Blocks)
	for account, bal := range l.Balances {
		fmt.Printf("  %-10s : %.2f\n", account, bal)
	}
}

func (cli *CLI) validateBlockchain() {
	isValid, badIndex, err := cli.bc.ValidateChain()
	if isValid {
		fmt.Println("Blockchain is VALID!")
	} else {
		fmt.Printf("Blockchain INVALID at Block #%d: %v\n", badIndex, err)
	}
}
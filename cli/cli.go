package cli

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"toyblockchain/block"
	"toyblockchain/chain"
	"toyblockchain/ledger"
	"toyblockchain/p2p"
	"toyblockchain/wallet"
)

type CLI struct {
	node   *p2p.Node
	wallet *wallet.Wallet
	reader *bufio.Reader
}

func (cli *CLI) Run() {
	port := flag.String("port", "8001", "Port for this node")
	peersFlag := flag.String("peers", "", "Comma-separated peer addresses")
	flag.Parse()

	cli.reader = bufio.NewReader(os.Stdin)

	w, err := wallet.NewWallet()
	if err != nil {
		fmt.Printf("Failed to create wallet: %v\n", err)
		return
	}
	cli.wallet = w

	bc := chain.NewBlockchain(2) // Initial difficulty 2
	var initialPeers []string
	if *peersFlag != "" {
		initialPeers = strings.Split(*peersFlag, ",")
	}

	cli.node = p2p.NewNode(*port, initialPeers, bc)
	go cli.node.StartServer()

	// Initial Sync
	if len(initialPeers) > 0 {
		go func() {
			timeSleep()
			cli.node.SyncWithNetwork()
		}()
	}

	cli.menu()
}

func timeSleep() {
	// brief pause for peer server readiness
	for i := 0; i < 50000000; i++ {
	}
}

func (cli *CLI) menu() {
	for {
		fmt.Printf("\n========== NODE :%s (Wallet: %s...) ==========\n", cli.node.Port, cli.wallet.Address[:8])
		fmt.Println("1. Add Faucet Transaction (Get Coins)")
		fmt.Println("2. Send Signed Transaction")
		fmt.Println("3. Mine Mempool Block & Broadcast")
		fmt.Println("4. Show Balances")
		fmt.Println("5. Show Chain Dump")
		fmt.Println("6. Sync with Peers")
		fmt.Println("7. Exit")
		fmt.Print("Enter choice (1-7): ")

		choice, _ := cli.reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			cli.faucetTx()
		case "2":
			cli.sendTx()
		case "3":
			cli.mineBlock()
		case "4":
			cli.showBalances()
		case "5":
			cli.showChain()
		case "6":
			cli.node.SyncWithNetwork()
			fmt.Println("Sync complete.")
		case "7":
			os.Exit(0)
		}
	}
}

func (cli *CLI) faucetTx() {
	tx := block.Transaction{
		Sender:    ledger.FaucetAddress,
		Recipient: cli.wallet.Address,
		Amount:    100,
	}
	tx.ID = tx.CalculateID()
	cli.node.Mempool.Add(tx)
	go cli.node.BroadcastTx(tx)
	fmt.Printf("100 coins requested from FAUCET. Added to Mempool.\n")
}

func (cli *CLI) sendTx() {
	fmt.Print("Enter Recipient Address (Hex): ")
	to, _ := cli.reader.ReadString('\n')
	to = strings.TrimSpace(to)

	fmt.Print("Enter Amount: ")
	amtStr, _ := cli.reader.ReadString('\n')
	amt, _ := strconv.ParseFloat(strings.TrimSpace(amtStr), 64)

	tx := block.Transaction{
		Sender:    cli.wallet.Address,
		Recipient: to,
		Amount:    amt,
	}
	tx.Signature = cli.wallet.Sign(tx.HashData())
	tx.ID = tx.CalculateID()

	cli.node.Mempool.Add(tx)
	go cli.node.BroadcastTx(tx)
	fmt.Println("Transaction signed & broadcasted to peers.")
}

func (cli *CLI) mineBlock() {
	b, err := cli.node.MinePendingBlock()
	if err != nil {
		fmt.Printf("Mining failed: %v\n", err)
		return
	}
	fmt.Printf("Mined Block #%d! Nonce: %d | Hash: %s\n", b.Index, b.Nonce, b.Hash[:16])
}

func (cli *CLI) showBalances() {
	l := ledger.NewLedger(cli.node.BC.Blocks)
	fmt.Println("\n--- Account Balances ---")
	for acc, bal := range l.Balances {
		fmt.Printf("  %s : %.2f\n", acc, bal)
	}
}

func (cli *CLI) showChain() {
	fmt.Println("\n--- Current Blockchain ---")
	for _, b := range cli.node.BC.Blocks {
		fmt.Printf("[Block #%d] Hash: %s | Prev: %s | Txs: %d\n", b.Index, b.Hash[:12], b.PrevHash[:12], len(b.Transactions))
	}
}
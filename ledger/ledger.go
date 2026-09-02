package ledger

import (
	"errors"
	"toyblockchain/block"
	"toyblockchain/wallet"
)

const FaucetAddress = "FAUCET"

type Ledger struct {
	Balances map[string]float64
}

func NewLedger(blocks []block.Block) *Ledger {
	l := &Ledger{
		Balances: make(map[string]float64),
	}
	l.Recompute(blocks)
	return l
}

func (l *Ledger) Recompute(blocks []block.Block) {
	l.Balances = make(map[string]float64)
	for _, b := range blocks {
		for _, tx := range b.Transactions {
			l.ApplyTransaction(tx)
		}
	}
}

func (l *Ledger) ApplyTransaction(tx block.Transaction) {
	if tx.Sender != FaucetAddress {
		l.Balances[tx.Sender] -= tx.Amount
	}
	l.Balances[tx.Recipient] += tx.Amount
}

func (l *Ledger) ValidateTransaction(tx block.Transaction) error {
	if tx.Amount <= 0 {
		return errors.New("transaction amount must be greater than zero")
	}

	// FAUCET එකට signature අවශ්‍ය නැත
	if tx.Sender == FaucetAddress {
		return nil
	}

	// 1. Digital Signature පරීක්ෂාව
	if len(tx.PublicKey) == 0 || tx.Signature == "" {
		return errors.New("transaction must be digitally signed")
	}

	isValidSig := wallet.VerifySignature(tx.PublicKey, tx.HashData(), tx.Signature)
	if !isValidSig {
		return errors.New("invalid digital signature: sender authentication failed")
	}

	// 2. Overspending පරීක්ෂාව
	currentBalance := l.Balances[tx.Sender]
	if currentBalance < tx.Amount {
		return errors.New("insufficient funds: overspending transaction rejected")
	}

	return nil
}

func (l *Ledger) GetBalance(account string) float64 {
	return l.Balances[account]
}
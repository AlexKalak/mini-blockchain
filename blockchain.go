package main

import (
	"bytes"
	"crypto/ecdsa"
	"encoding/hex"
	"errors"
	"fmt"
	"os"

	"github.com/boltdb/bolt"
)

type Blockchain struct {
	tip []byte
	db  *bolt.DB
}

const genesisCoinbaseData = "The Times 03/Jan/2009 Chancellor on brink of second bailout for banks"

func dbExists() bool {
	if _, err := os.Stat(dbFile); os.IsNotExist(err) {
		return false
	}

	return true
}

func CreateBlockchain(address string) *Blockchain {
	if dbExists() {
		fmt.Println("Blockchain already exists")
		os.Exit(1)
	}

	var tip []byte
	db, err := bolt.Open(dbFile, 0o600, nil)
	if err != nil {
		panic(err)
	}

	err = db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		if b == nil {
			coinbasetTX := NewCoinbaseTX(address, genesisCoinbaseData)
			genesis := NewGenesisBlock(coinbasetTX)
			b, err := tx.CreateBucket([]byte(blocksBucket))
			if err != nil {
				return err
			}

			err = b.Put(genesis.Hash, genesis.Serialize())
			if err != nil {
				return err
			}
			err = b.Put([]byte("l"), genesis.Hash)
			if err != nil {
				return err
			}
			tip = genesis.Hash

		} else {
			tip = b.Get([]byte("l"))
		}

		return nil
	})
	if err != nil {
		panic(err)
	}

	bc := Blockchain{tip, db}
	return &bc
}

func NewBlockchain() *Blockchain {
	if !dbExists() {
		fmt.Println("Blockchain not found. Create one first")
		os.Exit(1)
	}

	var tip []byte
	db, err := bolt.Open(dbFile, 0o600, nil)
	if err != nil {
		panic(err)
	}

	err = db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		tip = b.Get([]byte("l"))
		return nil
	})
	if err != nil {
		panic(err)
	}

	bc := Blockchain{tip, db}
	return &bc
}

func (bc *Blockchain) MineBlock(transactions []*Transaction) {
	var lastHash []byte
	for _, tx := range transactions {
		isValid := bc.VerifyTransaction(tx)
		if !isValid {
			panic("Not valid transacion")
		}
	}
	err := bc.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		lastHash = b.Get([]byte("l"))

		return nil
	})
	if err != nil {
		panic("Unable to add block")
	}

	newBlock := NewBlock(transactions, lastHash)

	err = bc.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		err := b.Put(newBlock.Hash, newBlock.Serialize())
		if err != nil {
			return err
		}
		err = b.Put([]byte("l"), newBlock.Hash)
		if err != nil {
			return err
		}
		bc.tip = newBlock.Hash
		return nil
	})
	if err != nil {
		panic(err)
	}
}

func (bc *Blockchain) Iterator() *BlockchainIterator {
	bci := &BlockchainIterator{bc.tip, bc.db}

	return bci
}

type BlockchainIterator struct {
	currentHash []byte
	db          *bolt.DB
}

func (bci *BlockchainIterator) Next() *Block {
	var block *Block

	err := bci.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		encodedBlock := b.Get(bci.currentHash)
		block = DeserializeBlock(encodedBlock)

		return nil
	})
	if err != nil {
		panic(err)
	}

	bci.currentHash = block.PrevBlockHash

	return block
}

func (bc *Blockchain) FindUnspentTransactions(hashPubKey []byte) []*Transaction {
	unspentTXs := make([]*Transaction, 0)

	// Indexes of spent outputs inside transaction
	spentTXOs := make(map[string][]int)

	bci := bc.Iterator()
	for {
		block := bci.Next()

		// Watch all outputs
		for _, tx := range block.Transactions {
			txID := hex.EncodeToString(tx.ID)

		Outputs:
			for outIdx, out := range tx.Vout {
				// Check if output is spent
				if spentTXOs[txID] != nil {
					for _, spentOutIdx := range spentTXOs[txID] {
						if spentOutIdx == outIdx {
							continue Outputs
						}
					}
				}

				if out.IsLockedWithKey(hashPubKey) {
					unspentTXs = append(unspentTXs, tx)
				}

			}
			// Match inputs to spentOutputs only if it is not coinbase transacation
			if tx.IsCoinbase() == false {
				for _, in := range tx.Vin {
					if in.UsesKey(hashPubKey) {
						inTxID := hex.EncodeToString(in.Txid)
						spentTXOs[inTxID] = append(spentTXOs[inTxID], in.Vout)
					}
				}
			}

		}
		if len(block.PrevBlockHash) == 0 {
			break
		}
	}

	return unspentTXs
}

func (bc *Blockchain) FindUTXO(hashPubKey []byte) []TXOutput {
	var UTXOs []TXOutput
	unspendTXs := bc.FindUnspentTransactions(hashPubKey)

	for _, tx := range unspendTXs {
		for _, out := range tx.Vout {
			if out.IsLockedWithKey(hashPubKey) {
				UTXOs = append(UTXOs, out)
			}
		}
	}

	return UTXOs
}

func (bc *Blockchain) FindTransaction(txID []byte) (*Transaction, error) {
	bci := bc.Iterator()

	for {
		block := bci.Next()

		for _, tx := range block.Transactions {
			if bytes.Compare(tx.ID, txID) == 0 {
				return tx, nil
			}
		}

		if len(block.PrevBlockHash) == 0 {
			break
		}
	}

	return nil, errors.New("Transaction not found")
}

func (bc *Blockchain) SignTransaction(tx *Transaction, privKey *ecdsa.PrivateKey) {
	prevTXs := make(map[string]Transaction)

	for _, txIn := range tx.Vin {
		prevTx, err := bc.FindTransaction(txIn.Txid)
		if err != nil {
			panic(err)
		}
		prevTXs[hex.EncodeToString(prevTx.ID)] = *prevTx
	}

	tx.Sign(privKey, prevTXs)
}

func (bc *Blockchain) VerifyTransaction(tx *Transaction) bool {
	prevTXs := make(map[string]Transaction)

	for _, txIn := range tx.Vin {
		prevTx, err := bc.FindTransaction(txIn.Txid)
		if err != nil {
			panic(err)
		}
		prevTXs[hex.EncodeToString(prevTx.ID)] = *prevTx
	}

	return tx.Verify(prevTXs)
}

func (bc *Blockchain) FindSpendableOutputs(hashedPubKey []byte, amount int) (int, map[string][]int) {
	usedInAccumulationUTXOs := make(map[string][]int)
	unspentTransactions := bc.FindUnspentTransactions(hashedPubKey)
	accumulated := 0

Work:
	for _, tx := range unspentTransactions {
		txID := hex.EncodeToString(tx.ID)
		for outIdx, out := range tx.Vout {
			if accumulated >= amount {
				break Work
			}

			if out.IsLockedWithKey(hashedPubKey) {
				accumulated += out.Value
				usedInAccumulationUTXOs[txID] = append(usedInAccumulationUTXOs[txID], outIdx)
			}
		}
	}

	return accumulated, usedInAccumulationUTXOs
}

func (bc *Blockchain) NewUTXOTransaction(from, to string, amount int) *Transaction {
	txInputs := []TXInput{}
	txOutputs := []TXOutput{}

	wallets, err := NewWallets()
	if err != nil {
		panic(err)
	}

	wallet := wallets.GetWallet(from)
	fromHashPubKey := HashPubKey(wallet.PublicKey)

	acc, validOutputs := bc.FindSpendableOutputs(fromHashPubKey, amount)
	fmt.Println("acc: ", acc)
	fmt.Println("validOutput: ", validOutputs)

	if acc < amount {
		fmt.Println("Not enough funds")
		os.Exit(1)
	}

	for txIDstring, outs := range validOutputs {
		txIDbytes, err := hex.DecodeString(txIDstring)
		if err != nil {
			panic(err)
		}

		for _, out := range outs {
			txInput := TXInput{txIDbytes, out, nil, wallet.PublicKey}
			txInputs = append(txInputs, txInput)
		}
	}

	txOutputs = append(txOutputs, *NewTXOutput(amount, to))

	if acc > amount {
		exchangeOutput := NewTXOutput(acc-amount, from)
		txOutputs = append(txOutputs, *exchangeOutput)
	}

	fmt.Println("TXIN: ", ConvertToJSON(txInputs))
	fmt.Println("TXOUT: ", ConvertToJSON(txOutputs))
	tx := Transaction{nil, txInputs, txOutputs}

	tx.SetID()
	bc.SignTransaction(&tx, &wallet.PrivateKey)
	if !bc.VerifyTransaction(&tx) {
		fmt.Println("NOT VALID TRANSACTION AFTER SIGNING")
		os.Exit(1)
	}

	return &tx
}

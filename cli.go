package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
)

type CLI struct {
	bc *Blockchain
}

func (cli *CLI) printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  addblock -data BLOCK_DATA - add a block to the blockchain")
	fmt.Println("  printchain - print all the blocks of the blockchain")
	fmt.Println("  getbalance -address - get balance of adderss in existing blockchain")
	fmt.Println("  createblockchain -address - create blockchain with genesis on address")
	fmt.Println("  send -from FROM -to TO -amount AMOUNT - create blockchain with genesis on address")
}

func (cli *CLI) validateArgs() {
	if len(os.Args) < 2 {
		cli.printUsage()
		os.Exit(1)
	}
}

func (cli *CLI) Run() {
	cli.validateArgs()

	addBlockCmd := flag.NewFlagSet("addblock", flag.ExitOnError)
	printChainCmd := flag.NewFlagSet("printchain", flag.ExitOnError)
	getBalanceCmd := flag.NewFlagSet("getbalance", flag.ExitOnError)
	createBlockchainCmd := flag.NewFlagSet("createblockchain", flag.ExitOnError)
	createWalletCmd := flag.NewFlagSet("createwallet", flag.ExitOnError)
	sendCmd := flag.NewFlagSet("send", flag.ExitOnError)
	getAddressesCmd := flag.NewFlagSet("getaddresses", flag.ExitOnError)

	addBlockData := addBlockCmd.String("data", "", "Block data")
	getBalanceAddress := getBalanceCmd.String("address", "", "The address to get balance for")
	createBlockchainAddress := createBlockchainCmd.String("address", "", "Blockchain genesis block address")
	sendFrom := sendCmd.String("from", "", "Sender address")
	sendTo := sendCmd.String("to", "", "Receiver address")
	sendAmount := sendCmd.String("amount", "", "Amount of currency")
	getAddressesIsWithBalance := getAddressesCmd.Bool("withbalance", false, "With balance bool value")

	switch os.Args[1] {
	case "addblock":
		err := addBlockCmd.Parse(os.Args[2:])
		if err != nil {
			panic(err)
		}
	case "printchain":
		err := printChainCmd.Parse(os.Args[2:])
		if err != nil {
			panic(err)
		}
	case "getbalance":
		err := getBalanceCmd.Parse(os.Args[2:])
		if err != nil {
			panic(err)
		}
	case "createblockchain":
		err := createBlockchainCmd.Parse(os.Args[2:])
		if err != nil {
			panic(err)
		}
	case "send":
		err := sendCmd.Parse(os.Args[2:])
		if err != nil {
			panic(err)
		}
	case "createwallet":
		err := createWalletCmd.Parse(os.Args[2:])
		if err != nil {
			panic(err)
		}
	case "getaddresses":
		err := getAddressesCmd.Parse(os.Args[2:])
		if err != nil {
			panic(err)
		}
	default:
		cli.printUsage()
		os.Exit(1)
	}

	if addBlockCmd.Parsed() {
		if *addBlockData == "" {
			addBlockCmd.Usage()
			os.Exit(1)
		}
		cli.addBlock(*addBlockData)
	}

	if printChainCmd.Parsed() {
		cli.printChain()
	}

	if getBalanceCmd.Parsed() {
		if *getBalanceAddress == "" {
			getBalanceCmd.Usage()
			os.Exit(1)
		}
		cli.getBalance(*getBalanceAddress)
	}

	if createBlockchainCmd.Parsed() {
		if *createBlockchainAddress == "" {
			createBlockchainCmd.Usage()
			os.Exit(1)
		}
		cli.createBlockchain(*createBlockchainAddress)
	}

	if sendCmd.Parsed() {
		if *sendFrom == "" || *sendTo == "" || *sendAmount == "" {
			sendCmd.Usage()
			os.Exit(1)
		}

		cli.send(*sendFrom, *sendTo, *sendAmount)
	}

	if createWalletCmd.Parsed() {
		cli.createWallet()
	}
	if getAddressesCmd.Parsed() {
		cli.getAddresses(*getAddressesIsWithBalance)
	}
}

func (cli *CLI) addBlock(data string) {
	// bc.AddNewBlock(data)
	fmt.Println("Success")
}

func (cli *CLI) printChain() {
	bc := NewBlockchain()
	defer bc.db.Close()

	bci := bc.Iterator()

	for {
		block := bci.Next()

		fmt.Printf("Block: %s", ConvertToJSON(block))
		pow := NewProofOfWork(block)
		fmt.Printf("Is valid: %t", pow.Validate())
		fmt.Println("")

		if len(block.PrevBlockHash) == 0 {
			break
		}
	}
}

func (cli *CLI) getBalance(address string) {
	bc := NewBlockchain()
	defer bc.db.Close()

	wallets, err := NewWallets()
	if err != nil {
		panic(err)
	}

	wallet := wallets.GetWallet(address)
	hashPubKey := HashPubKey(wallet.PublicKey)

	balance := 0
	UTXOs := bc.FindUTXO(hashPubKey)
	for _, out := range UTXOs {
		balance += out.Value
	}

	fmt.Println("Your balance :", balance)
}

func (cli *CLI) createBlockchain(address string) {
	CreateBlockchain(address)
}

func (cli *CLI) send(from string, to string, amount string) {
	bc := NewBlockchain()
	defer bc.db.Close()

	amountInt, err := strconv.Atoi(amount)
	if err != nil {
		fmt.Println("amount should be an integer")
		os.Exit(1)
	}

	tx := bc.NewUTXOTransaction(from, to, amountInt)

	blockTransactions := []*Transaction{tx}
	bc.MineBlock(blockTransactions)

	fmt.Println("SUCCESS!!")
}

func (cli *CLI) createWallet() {
	wallets, err := NewWallets()
	if err != nil {
		fmt.Println("LHELEJ")
		panic(err)
	}

	fmt.Println("Creating wallet")

	wallets.CreateWallet()
}

func (cli *CLI) getAddresses(withBalance bool) {
	wallets, err := NewWallets()
	if err != nil {
		fmt.Println("LHELEJ")
		panic(err)
	}

	addresses := wallets.GetAddresses()

	if withBalance {
		cli.getAddressesWithBalance(wallets, addresses)
	} else {
		cli.getAddressesWithoutBalance(addresses)
	}
}

func (cli *CLI) getAddressesWithoutBalance(addresses []string) {
	for _, address := range addresses {
		fmt.Println("Address: ", address)
	}
}

func (cli *CLI) getAddressesWithBalance(wallets *Wallets, addresses []string) {
	bc := NewBlockchain()
	defer bc.db.Close()

	for _, address := range addresses {
		wallet := wallets.GetWallet(address)
		balance := 0

		UTXOs := bc.FindUTXO(HashPubKey(wallet.PublicKey))
		for _, out := range UTXOs {
			balance += out.Value
		}
		fmt.Println("Address: ", address, " balance: ", balance)
	}
}

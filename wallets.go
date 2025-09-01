package main

import (
	"bytes"
	"crypto/x509"
	"encoding/gob"
	"fmt"
	"io/ioutil"
	"os"
)

const walletFile = "wallets"

type Wallets struct {
	Wallets map[string]*Wallet
}

func NewWallets() (*Wallets, error) {
	wallets := Wallets{}
	wallets.Wallets = make(map[string]*Wallet)

	err := wallets.LoadFromFile()
	return &wallets, err
}

func (ws *Wallets) CreateWallet() string {
	wallet := NewWallet()
	address := fmt.Sprintf("%s", wallet.GetAddress())

	ws.Wallets[address] = wallet
	ws.SaveToFile()
	fmt.Println(ConvertToJSON(ws.Wallets))

	return address
}

func (ws *Wallets) Serialize() map[string]SerializedWallet {
	serializedWallets := make(map[string]SerializedWallet)

	for address, wallet := range ws.Wallets {
		serializedWallets[address] = wallet.Serialize()
	}

	return serializedWallets
}

func DeserializeWallets(serialzedWallets map[string]SerializedWallet) *Wallets {
	walletsMap := make(map[string]*Wallet)

	for address, serializedWallet := range serialzedWallets {
		privateKey, err := x509.ParseECPrivateKey(serializedWallet.PrivateKeyBytes)
		if err != nil {
			panic(err)
		}

		wallet := Wallet{
			PrivateKey: *privateKey,
			PublicKey:  serializedWallet.PublicKeyBytes,
		}

		walletsMap[address] = &wallet
	}

	return &Wallets{walletsMap}
}

func (ws *Wallets) GetAddresses() []string {
	var addresses []string
	for address := range ws.Wallets {
		addresses = append(addresses, address)
	}

	return addresses
}

func (ws *Wallets) GetWallet(address string) Wallet {
	return *ws.Wallets[address]
}

func (ws *Wallets) LoadFromFile() error {
	if _, err := os.Stat(walletFile); os.IsNotExist(err) {
		os.Create(walletFile)
	}

	fileContent, err := ioutil.ReadFile(walletFile)
	if err != nil {
		fmt.Println("Unable to load wallets file")
		return nil
	}

	var serializedWallets map[string]SerializedWallet
	gob.Register(SerializedWallet{})
	decoder := gob.NewDecoder(bytes.NewReader(fileContent))
	err = decoder.Decode(&serializedWallets)
	if err != nil {
		fmt.Println("Unable to decode wallets file")
		return nil
	}

	wallets := DeserializeWallets(serializedWallets)
	ws.Wallets = wallets.Wallets

	return nil
}

func (ws *Wallets) SaveToFile() {
	var content bytes.Buffer

	gob.Register(SerializedWallet{})

	encoder := gob.NewEncoder(&content)
	err := encoder.Encode(ws.Serialize())
	if err != nil {
		panic(err)
	}

	err = ioutil.WriteFile(walletFile, content.Bytes(), 0o664)
	if err != nil {
		panic(err)
	}
}

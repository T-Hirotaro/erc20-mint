package main

import (
	"context"
	"encoding/json"
	"log"
	"math/big"
	"net/http"
	"os"
	"time"

	"erc20-mint.com/api/token"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
)

type mintReq struct {
	Address string `json:"address"`
	Amount  int64  `json:"amount"`
}

func init() {
	_ = godotenv.Load("../.env")
}

func getEnv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("ENVが空: %s", k)
	}
	return v
}

func trim0x(s string) string {
	if len(s) >= 2 && s[:2] == "0x" {
		return s[2:]
	}
	return s
}

func main() {
	rpcURL := getEnv("ETH_RPC_URL")
	privHex := getEnv("PRIVATE_KEY")
	tokenAddr := common.HexToAddress(getEnv("TOKEN_ADDRESS"))

	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	priv, err := crypto.HexToECDSA(trim0x(privHex))
	if err != nil {
		log.Fatal(err)
	}

	tkn, err := token.NewMint(tokenAddr, client)
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/mint", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}

		var req mintReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		to := common.HexToAddress(req.Address)
		amount := big.NewInt(req.Amount)

		chainID, _ := client.NetworkID(r.Context())
		auth, _ := bind.NewKeyedTransactorWithChainID(priv, chainID)
		ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
		defer cancel()
		auth.Context = ctx

		tx, err := tkn.Mint(auth, to, amount)
		if err != nil {
			http.Error(w, "mint失敗: "+err.Error(), 500)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"tx":     tx.Hash().Hex(),
			"to":     to.Hex(),
			"amount": amount.String(),
		})
	})

	log.Println("port:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

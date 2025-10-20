package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/gagliardetto/solana-go"
	"github.com/gin-gonic/gin"
	"log"
	"os"
)

var payer solana.PrivateKey

func main() {
	r := gin.Default()

	data, err := os.ReadFile("./keys.json")
	if err != nil {
		panic(err)
	}
	var file JsonFile
	err = json.NewDecoder(bytes.NewBuffer(data)).Decode(&file)
	if err != nil {
		panic(err)
	}
	fmt.Printf("file content := %v", file)

	payer := loadPrivateKeyFromJSON("./signer.json")

	r.POST("/sign", func(c *gin.Context) {
		var signRequestData SignRequestData
		decoder := json.NewDecoder(c.Request.Body)
		err := decoder.Decode(&signRequestData)
		if err != nil {
			c.JSON(200, gin.H{
				"error": "bad Request Body",
			})
			return
		}
		// chcemy sprawdzic czy podpis jest poprawny --> dane są podpisane elektoronicznie przez użytkownika

		// chcemy sprawdzić czy osoba podpisująca jest uprawniona do głosowania

		// done nie musimy sprawdzać czy podpis transakcji jest poprawny bo jeżeli nie jest to walidatorzy nie przepuszczą transakcji

		// chcemy sprawdzić czy sama transakcja jest poprawna - address konta, instrukcja itd

		// symulowanie transakcji aby sprawdzić czy instrukcje sa poprawne aby nie podpisywać transakcji która i tak sie wysypie
		tx, err := solana.TransactionFromBase64(signRequestData.Transaction)
		if err != nil {
			log.Fatal(err)
		}

		_, _ = tx.PartialSign(func(pub solana.PublicKey) *solana.PrivateKey {

			return payer
		})
		res, _ := tx.MarshalBinary()
		c.JSON(
			200, gin.H{"transaction": base64.URLEncoding.EncodeToString(res)},
		)
	})

	_ = r.Run(":8080")
}

func loadPrivateKeyFromJSON(path string) *solana.PrivateKey {
	raw, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}

	var nums []uint8
	if err := json.Unmarshal(raw, &nums); err != nil {
		log.Fatal(err)
	}

	// 64 bajty: 32 sekret + 32 public
	pk := solana.PrivateKey(nums)
	fmt.Printf("publicKey := %v", pk.PublicKey())
	if len(pk) != 64 {
		log.Fatalf("unexpected key length: %d", len(pk))
	}
	return &pk
}

func validateSignature() (res bool) {
	// todo check if signature is proper
	return
}

type SignRequestData struct {
	Transaction string `json:"transaction"`
	Signature   string `json:"signature"`
}

type JsonFile struct {
	PrivateKey string `json:"privateKey"`
}

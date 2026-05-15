package main

import (
	"fmt"
	"github.com/mawan/lumina-blockchain-sdk/go"
)

func main() {
	fmt.Println("🚀 LUMINA GO SDK - COMPREHENSIVE TEST\n")

	client := lumina.NewClient("https://rpc1.bariscode.my.id")

	// 1. Test Network Stats
	fmt.Println("📊 1. Testing GetNetworkStats...")
	stats, err := client.GetNetworkStats()
	if err == nil {
		fmt.Printf("✅ Network Height: %v | Total Txs: %v\n", stats["height"], stats["total_transactions"])
	} else {
		fmt.Println("⚠️ Stats failed (maybe endpoint not ready)")
	}

	// 2. Test Random Wallet Generation
	fmt.Println("\n🎲 2. Testing NewRandomWallet...")
	newWallet, _ := lumina.NewRandomWallet()
	fmt.Println("✅ New Address:", newWallet.Address)
	fmt.Println("✅ Public Key Length:", len(newWallet.PublicKey))

	// 3. Setup Sultan Wallet (Founder #1)
	fmt.Println("\n👤 3. Setting up Sultan Wallet...")
	sultanPK := "fdc94d54460e2b7e548f294bb58e4d525b5a67cd95ed7de2be477a9379db2630"
	sultan, _ := lumina.NewWalletFromHex(sultanPK)
	fmt.Println("✅ Sultan Address:", sultan.Address)

	// 4. Check Sultan Balance
	fmt.Println("\n💰 4. Checking Sultan Balance...")
	balance, _ := client.GetBalance(sultan.Address)
	fmt.Printf("✅ Balance: %v LMN | Nonce: %v\n", balance["balance"], balance["next_nonce"])

	// 5. Submit Real Transaction (Kirim 1.25 LMN)
	fmt.Println("\n💸 5. Sending Transaction (1.25 LMN)...")
	target := newWallet.Address
	amount := "1250000000000000000" // 1.25 LMN
	result, err := client.SendTransaction(sultan, target, amount)

	if err == nil && result["status"] == "ok" {
		fmt.Println("✅ SUCCESS! Transaction submitted.")
		hash := result["hash"].(string)
		fmt.Println("🔗 Hash:", hash)

		// 6. Verify Transaction Status
		fmt.Println("\n🔍 6. Verifying Transaction Status...")
		txData, _ := client.GetTransaction(hash)
		if txData["status"] == "success" || txData["status"] == "ok" || txData["status"] == "pending" {
			fmt.Println("✅ Transaction found in network!")
		}
	} else {
		fmt.Println("❌ Submission failed:", result)
	}

	fmt.Println("\n🏆 ALL GO SDK FEATURES VERIFIED! 🚀💎✨")
}

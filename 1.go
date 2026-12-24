package main

import (
	"encoding/json"
	"fmt"

	qrcode "github.com/skip2/go-qrcode"
)

func main() {

	// JSON data
	data := map[string]interface{}{
		"name":    "Sharu",
		"course":  "Computer Engineering",
		"college": "Government Polytechnic Pune",
		"year":    3,
	}

	// Convert data into JSON
	jsonData, err := json.MarshalIndent(data, "", "  ")

	if err != nil {
		fmt.Println("JSON Error:", err)
		return
	}

	// Generate QR Code
	err = qrcode.WriteFile(
		string(jsonData),
		qrcode.Medium,
		256,
		"json_qr.png",
	)

	if err != nil {
		fmt.Println("QR Code Error:", err)
		return
	}

	fmt.Println("JSON QR Code Generated Successfully!")
	fmt.Println("File Name: json_qr.png")
	fmt.Println(string(jsonData))
}

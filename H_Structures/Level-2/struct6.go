package main

import (
	"fmt"
	"log"

	qrcode "github.com/skip2/go-qrcode"
)

// Structure to store contact details
type Contact struct {
	Name    string
	Phone   string
	Email   string
	Address string
	Company string
	Website string
}

// Function to generate QR code
func generateQR(c Contact) error {

	// Creating vCard data
	vcard := fmt.Sprintf(
		`BEGIN:VCARD
VERSION:3.0
FN:%s
TEL;TYPE=CELL:%s
EMAIL:%s
ADR:;;%s
ORG:%s
URL:%s
END:VCARD`,
		c.Name,
		c.Phone,
		c.Email,
		c.Address,
		c.Company,
		c.Website,
	)

	// Generate QR code
	err := qrcode.WriteFile(
		vcard,
		qrcode.Medium,
		400,
		"contact_qr.png",
	)

	if err != nil {
		return err
	}

	fmt.Println("QR Code generated successfully!")
	fmt.Println("File saved as contact_qr.png")

	return nil
}

func main() {

	// Creating contact object
	myContact := Contact{
		Name:    "Sharvari Sutar",
		Phone:   "+91 9876543210",
		Email:   "sharvari@example.com",
		Address: "Nashik, Maharashtra, India",
		Company: "Scaler",
		Website: "https://example.com",
	}

	// Calling function
	err := generateQR(myContact)

	if err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"hotel-chaincode/internal/delivery/fabric"
	"log"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

func main() {
	chaincode, err := contractapi.NewChaincode(new(fabric.BookingContract))
	if err != nil {
		log.Fatalf("Error creating booking chaincode: %v", err)
	}
	if err := chaincode.Start(); err != nil {
		log.Fatalf("Error starting booking chaincode: %v", err)
	}
}

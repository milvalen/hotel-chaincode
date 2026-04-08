# 📘 README

## Hotel Booking Chaincode (Hyperledger Fabric)

This project implements a **hotel room booking system** using Hyperledger Fabric. The chaincode is written in Go and follows **Clean Architecture**, separating domain, usecase, repository, and delivery layers.

---

## ⚙️ Prerequisites

* Docker & Docker Compose
* Go >= 1.20
* Git

Check versions:

```bash
docker --version
go version
```

## 🚀 1. Start Fabric Test Network

```bash
git clone https://github.com/hyperledger/fabric-samples.git
cd fabric-samples/test-network
export PATH=${PWD}/../bin:$PATH
source chaincode/hotel-chaincode/setOrgEnv.sh org1   # for Org1
```

After this, `peer` commands (invoke/query) will work correctly.

This will start:

* Peer node
* Orderer
* Channel `mychannel`

---

## 📦 2. Deploy Chaincode

1. Copy `hotel-chaincode` to `fabric-samples/test-network/chaincode/hotel-chaincode`:

``` Markdown
chaincode/
└── hotel-chaincode/
    ├── go.mod
```

1. Initialize Go modules:

```bash
cd chaincode/hotel-chaincode
go mod tidy
```

1. Deploy:

```bash
cd ../../test-network
./network.sh deployCC \
  -ccn hotel-chaincode \
  -ccp chaincode/hotel-chaincode \
  -ccl go
```

---

## ✅ 3. Test Chaincode

### Create Booking

```bash
peer chaincode invoke \
  -o localhost:7050 \
  --ordererTLSHostnameOverride orderer.example.com \
  --tls --cafile $ORDERER_CA \
  -C mychannel \
  -n hotel-chaincode \
  --peerAddresses localhost:7051 \
  --tlsRootCertFiles $CORE_PEER_TLS_ROOTCERT_FILE \
  -c '{"function":"CreateBooking","Args":["2a4cbe1a-6321-42ce-a7f4-7f188323d233","3cc49241-3d53-4a36-8f98-d67b3b506868","fddb6a1e-427a-4d84-a64d-071bb2615c74","2026-04-10","2026-04-15"]}'
```

### Get Booking

```bash
peer chaincode query \
  -C mychannel \
  -n hotel-chaincode \
  -c '{"function":"GetBooking","Args":["2a4cbe1a-6321-42ce-a7f4-7f188323d233"]}'
```

Expected result:

```json
{
  "id": "2a4cbe1a-6321-42ce-a7f4-7f188323d233",
  "user_id": "3cc49241-3d53-4a36-8f98-d67b3b506868",
  "room_id": "fddb6a1e-427a-4d84-a64d-071bb2615c74",
  "from_date": "2026-04-10",
  "to_date": "2026-04-15",
  "status": "CREATED",
  "created_at": "2026-04-08T17:00:00Z"
}
```

### Confirm Booking

```bash
peer chaincode invoke \
  -o localhost:7050 \
  --ordererTLSHostnameOverride orderer.example.com \
  --tls --cafile $ORDERER_CA \
  -C mychannel \
  -n hotel-chaincode \
  --peerAddresses localhost:7051 \
  --tlsRootCertFiles $CORE_PEER_TLS_ROOTCERT_FILE \
  -c '{"function":"ConfirmBooking","Args":["2a4cbe1a-6321-42ce-a7f4-7f188323d233"]}'
```

### Cancel Booking

```bash
peer chaincode invoke \
  -o localhost:7050 \
  --ordererTLSHostnameOverride orderer.example.com \
  --tls --cafile $ORDERER_CA \
  -C mychannel \
  -n hotel-chaincode \
  --peerAddresses localhost:7051 \
  --tlsRootCertFiles $CORE_PEER_TLS_ROOTCERT_FILE \
  -c '{"function":"CancelBooking","Args":["2a4cbe1a-6321-42ce-a7f4-7f188323d233"]}'
```

---

## 🔄 4. Reset Network (if needed)

```bash
./network.sh down
./network.sh up createChannel -ca
```

---

## 💡 Notes

* `FromDate` and `ToDate` stored as `"YYYY-MM-DD"` for simplicity
* `CreatedAt` stored in full RFC3339 format
* Business logic is isolated from Fabric for testability
* Can be extended with **overbooking checks, roles, events, REST API**

---

## 💾 Suggested Commit Name

``` Markdown
feat: refactor booking chaincode to clean architecture with interfaces
```

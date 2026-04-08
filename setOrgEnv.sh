#!/bin/bash
# =============================================================================
# Fabric environment setup for Org1 and Org2
# Run from the test-network folder
# Usage:
#   source setOrgEnv.sh org1
#   source setOrgEnv.sh org2
# =============================================================================

if [ -z "$1" ]; then
  echo "Usage: source setOrgEnv.sh [org1|org2]"
  return 1
fi

ORG=$1
NETWORK_DIR=$PWD  # test-network
PROJECT_ROOT=$(dirname $NETWORK_DIR) 

case $ORG in
  org1)
    export CORE_PEER_LOCALMSPID="Org1MSP"
    export CORE_PEER_TLS_ENABLED=true
    export CORE_PEER_TLS_ROOTCERT_FILE=$NETWORK_DIR/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt
    export CORE_PEER_MSPCONFIGPATH=$NETWORK_DIR/organizations/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp
    export CORE_PEER_ADDRESS=localhost:7051
    export ORDERER_CA=$NETWORK_DIR/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem
    ;;
  org2)
    export CORE_PEER_LOCALMSPID="Org2MSP"
    export CORE_PEER_TLS_ENABLED=true
    export CORE_PEER_TLS_ROOTCERT_FILE=$NETWORK_DIR/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls/ca.crt
    export CORE_PEER_MSPCONFIGPATH=$NETWORK_DIR/organizations/peerOrganizations/org2.example.com/users/Admin@org2.example.com/msp
    export CORE_PEER_ADDRESS=localhost:9051
    export ORDERER_CA=$NETWORK_DIR/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem
    ;;
  *)
    echo "Unknown organization: $ORG"
    return 1
    ;;
esac

export FABRIC_CFG_PATH=$PROJECT_ROOT/config

echo "Environment variables set for $ORG"
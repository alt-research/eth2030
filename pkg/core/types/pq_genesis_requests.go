package types

// Private assignments for pq-fe2a31bd-xmss-v1; upstream contract addresses are TBD.
func PQGenesisRequestAddresses() [3]Address {
	return [3]Address{{18: 0x81, 19: 0xb7}, {18: 0x81, 19: 0xb8}, {18: 0x81, 19: 0xb9}}
}

func PQGenesisXMSSVerifierAddress() Address { return Address{18: 0x81, 19: 0xa4} }

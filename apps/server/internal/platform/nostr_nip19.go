package platform

import (
	"encoding/hex"
	"errors"
	"strings"
)

// NIP-19 shows Nostr keys and notes in bech32 (BIP-173): a readable prefix,
// 32 bytes in 5-bit groups and a 6-character checksum.

const bech32Alphabet = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"

func bech32Polymod(values []byte) uint32 {
	generator := [5]uint32{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3}
	check := uint32(1)
	for _, value := range values {
		top := check >> 25
		check = (check&0x1ffffff)<<5 ^ uint32(value)
		for i, term := range generator {
			if top>>i&1 == 1 {
				check ^= term
			}
		}
	}
	return check
}

func bech32Prefix(prefix string) []byte {
	out := make([]byte, 0, len(prefix)*2+1)
	for i := range len(prefix) {
		out = append(out, prefix[i]>>5)
	}
	out = append(out, 0)
	for i := range len(prefix) {
		out = append(out, prefix[i]&31)
	}
	return out
}

func regroupBits(data []byte, from, to uint, pad bool) ([]byte, bool) {
	var (
		buffer uint32
		bits   uint
		out    []byte
	)
	for _, value := range data {
		buffer = buffer<<from | uint32(value)
		bits += from
		for bits >= to {
			bits -= to
			out = append(out, byte(buffer>>bits&(1<<to-1)))
		}
		buffer &= 1<<bits - 1
	}
	if pad && bits > 0 {
		out = append(out, byte(buffer<<(to-bits)&(1<<to-1)))
	}
	return out, pad || (bits < from && buffer == 0)
}

func encodeNIP19(prefix, hexValue string) string {
	data, err := hex.DecodeString(hexValue)
	if err != nil || len(data) != 32 {
		return ""
	}
	groups, _ := regroupBits(data, 8, 5, true)
	check := bech32Polymod(append(append(bech32Prefix(prefix), groups...), 0, 0, 0, 0, 0, 0)) ^ 1
	for i := range 6 {
		groups = append(groups, byte(check>>(5*(5-i))&31))
	}
	var out strings.Builder
	out.WriteString(prefix + "1")
	for _, group := range groups {
		out.WriteByte(bech32Alphabet[group])
	}
	return out.String()
}

func decodeNIP19(value, prefix string) ([]byte, error) {
	invalid := errors.New("invalid NIP-19 value")
	encoded, ok := strings.CutPrefix(value, prefix+"1")
	if !ok || len(encoded) < 7 {
		return nil, invalid
	}
	groups := make([]byte, 0, len(encoded))
	for i := range len(encoded) {
		index := strings.IndexByte(bech32Alphabet, encoded[i])
		if index < 0 {
			return nil, invalid
		}
		groups = append(groups, byte(index))
	}
	if bech32Polymod(append(bech32Prefix(prefix), groups...)) != 1 {
		return nil, invalid
	}
	data, ok := regroupBits(groups[:len(groups)-6], 5, 8, false)
	if !ok || len(data) != 32 {
		return nil, invalid
	}
	return data, nil
}

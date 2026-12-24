package commands

import (
	"bytes"
	"encoding/binary"
	"unicode/utf16"
)

// plainText turns what Windows programs write into UTF-8. Their files and the
// text Windows PowerShell pipes to a program can start with a byte order mark,
// and its > writes UTF-16.
func plainText(data []byte) []byte {
	if rest, marked := bytes.CutPrefix(data, []byte{0xEF, 0xBB, 0xBF}); marked {
		return rest
	}
	var order binary.ByteOrder
	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		order = binary.LittleEndian
	case bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		order = binary.BigEndian
	default:
		return data
	}
	units := make([]uint16, 0, len(data)/2)
	for rest := data[2:]; len(rest) >= 2; rest = rest[2:] {
		units = append(units, order.Uint16(rest))
	}
	return []byte(string(utf16.Decode(units)))
}

// Package fontfile checks uploaded font files: the whole container, table by
// table, within fixed size limits.
package fontfile

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"

	"github.com/andybalholm/brotli"
	gofont "github.com/venusliang/go-font"
)

const maxDecodedFontBytes = 16 * 1024 * 1024

var woff2KnownTags = [...]string{
	"cmap", "head", "hhea", "hmtx", "maxp", "name", "OS/2", "post",
	"cvt ", "fpgm", "glyf", "loca", "prep", "CFF ", "VORG", "EBDT",
	"EBLC", "gasp", "hdmx", "kern", "LTSH", "PCLT", "VDMX", "vhea",
	"vmtx", "BASE", "GDEF", "GPOS", "GSUB", "EBSC", "JSTF", "MATH",
	"CBDT", "CBLC", "COLR", "CPAL", "SVG ", "sbix", "acnt", "avar",
	"bdat", "bloc", "bsln", "cvar", "fdsc", "feat", "fmtx", "fvar",
	"gvar", "hsty", "just", "lcar", "mort", "morx", "opbd", "prop",
	"trak", "Zapf", "Silf", "Glat", "Gloc", "Feat", "Sill",
}

type woff2Table struct {
	tag               string
	originalLength    uint32
	transformedLength uint32
	transformed       bool
}

// Validate checks a complete uploaded font container. The format is woff2, ttf or
// otf; variable fonts are accepted.
func Validate(content []byte, format string) error {
	if len(content) < 12 || len(content) > maxDecodedFontBytes {
		return fmt.Errorf("font size is invalid")
	}
	var tables map[string][]byte
	var err error
	if format == "woff2" {
		tables, err = decodeWOFF2Tables(content)
	} else {
		tables, err = decodeSFNTTables(content)
	}
	if err != nil {
		return err
	}
	if err := validateSFNTStructure(tables, format); err != nil {
		return err
	}
	if _, ok := tables["cmap"]; !ok {
		return fmt.Errorf("font is missing character mappings")
	}
	if _, ok := tables["name"]; !ok {
		return fmt.Errorf("font is missing names")
	}
	return nil
}

func convertWOFF2ToSFNT(content []byte) (serialized []byte, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			serialized = nil
			err = fmt.Errorf("font converter rejected the input")
		}
	}()
	font, err := gofont.ParseWOFF2(content)
	if err != nil {
		return nil, err
	}
	serialized, err = font.Serialize()
	if err != nil {
		return nil, err
	}
	if len(serialized) == 0 || len(serialized) > maxDecodedFontBytes {
		return nil, fmt.Errorf("generated SFNT exceeds the %d-byte limit", maxDecodedFontBytes)
	}
	return serialized, nil
}

func validateSFNTStructure(tables map[string][]byte, format string) error {
	head, maxp, hhea := tables["head"], tables["maxp"], tables["hhea"]
	if len(head) < 54 || binary.BigEndian.Uint32(head[12:16]) != 0x5f0f3cf5 {
		return fmt.Errorf("font has an invalid head table")
	}
	unitsPerEm := binary.BigEndian.Uint16(head[18:20])
	if unitsPerEm < 16 || unitsPerEm > 16384 {
		return fmt.Errorf("font units per em are invalid")
	}
	if len(maxp) < 6 || len(hhea) < 36 {
		return fmt.Errorf("font is missing bounded glyph metrics")
	}
	numGlyphs := int(binary.BigEndian.Uint16(maxp[4:6]))
	numMetrics := int(binary.BigEndian.Uint16(hhea[34:36]))
	if numGlyphs < 1 || numMetrics < 1 || numMetrics > numGlyphs || len(tables["hmtx"]) < numMetrics*4 {
		return fmt.Errorf("font glyph metrics are invalid")
	}
	if !validSFNTCmap(tables["cmap"]) {
		return fmt.Errorf("font character map is invalid")
	}
	if format == "ttf" && !validTTFOutlines(tables, head, numGlyphs) {
		return fmt.Errorf("TTF glyph outlines are invalid")
	}
	return nil
}

func validTTFOutlines(tables map[string][]byte, head []byte, numGlyphs int) bool {
	locationSize := 2
	if binary.BigEndian.Uint16(head[50:52]) == 1 {
		locationSize = 4
	}
	return len(tables["glyf"]) > 0 && len(tables["loca"]) >= (numGlyphs+1)*locationSize
}

func validSFNTCmap(table []byte) bool {
	if len(table) < 4 || binary.BigEndian.Uint16(table[:2]) != 0 {
		return false
	}
	count := int(binary.BigEndian.Uint16(table[2:4]))
	if count < 1 || 4+count*8 > len(table) {
		return false
	}
	for index := 0; index < count; index++ {
		record := table[4+index*8 : 12+index*8]
		platform := binary.BigEndian.Uint16(record[:2])
		offset := int(binary.BigEndian.Uint32(record[4:8]))
		if (platform != 0 && platform != 3) || offset < 4+count*8 || offset+4 > len(table) {
			continue
		}
		subtable := table[offset:]
		format := binary.BigEndian.Uint16(subtable[:2])
		var length int
		switch format {
		case 0, 2, 4, 6:
			length = int(binary.BigEndian.Uint16(subtable[2:4]))
		case 10, 12, 13:
			if len(subtable) < 8 {
				continue
			}
			length = int(binary.BigEndian.Uint32(subtable[4:8]))
		default:
			continue
		}
		if length >= 4 && length <= len(subtable) {
			return true
		}
	}
	return false
}

func decodeSFNTTables(content []byte) (map[string][]byte, error) {
	numTables := int(binary.BigEndian.Uint16(content[4:6]))
	directoryEnd := 12 + numTables*16
	if numTables < 1 || numTables > 255 || directoryEnd > len(content) {
		return nil, fmt.Errorf("font table directory is invalid")
	}
	tables := make(map[string][]byte, numTables)
	for index := 0; index < numTables; index++ {
		record := content[12+index*16 : 28+index*16]
		tag := string(record[:4])
		offset := uint64(binary.BigEndian.Uint32(record[8:12]))
		length := uint64(binary.BigEndian.Uint32(record[12:16]))
		end := offset + length
		if _, duplicate := tables[tag]; duplicate || offset%4 != 0 || offset < uint64(directoryEnd) || end < offset || end > uint64(len(content)) {
			return nil, fmt.Errorf("font contains an invalid table")
		}
		tables[tag] = content[int(offset):int(end)]
	}
	return tables, nil
}

//nolint:gocyclo // The binary parser keeps every WOFF2 structural and decompression-bomb check visible at one trust boundary.
func decodeWOFF2Tables(content []byte) (map[string][]byte, error) {
	if len(content) < 48 || string(content[:4]) != "wOF2" {
		return nil, fmt.Errorf("font is not a WOFF2 file")
	}
	if declared := binary.BigEndian.Uint32(content[8:12]); uint64(declared) != uint64(len(content)) {
		return nil, fmt.Errorf("WOFF2 declared length does not match upload")
	}
	numTables := int(binary.BigEndian.Uint16(content[12:14]))
	if numTables < 1 || numTables > 255 || binary.BigEndian.Uint16(content[14:16]) != 0 {
		return nil, fmt.Errorf("WOFF2 table directory header is invalid")
	}
	totalSFNTSize := uint64(binary.BigEndian.Uint32(content[16:20]))
	compressedSize := uint64(binary.BigEndian.Uint32(content[20:24]))
	minimumSFNTSize := uint64(12 + 16*numTables)
	if totalSFNTSize < minimumSFNTSize || totalSFNTSize > maxDecodedFontBytes || compressedSize == 0 {
		return nil, fmt.Errorf("WOFF2 decoded size is invalid")
	}
	if err := validateWOFF2OptionalSections(content); err != nil {
		return nil, err
	}

	offset := 48
	directory := make([]woff2Table, 0, numTables)
	seen := make(map[string]struct{}, numTables)
	var decodedLength uint64
	expectedSFNTSize := minimumSFNTSize
	for range numTables {
		if offset >= len(content) {
			return nil, fmt.Errorf("WOFF2 table directory is truncated")
		}
		flags := content[offset]
		offset++
		tagIndex := flags & 0x3f
		var tag string
		if tagIndex == 0x3f {
			if offset+4 > len(content) {
				return nil, fmt.Errorf("WOFF2 custom table tag is truncated")
			}
			tag = string(content[offset : offset+4])
			offset += 4
		} else {
			tag = woff2KnownTags[tagIndex]
		}
		if _, duplicate := seen[tag]; duplicate {
			return nil, fmt.Errorf("WOFF2 contains a duplicate table")
		}
		seen[tag] = struct{}{}
		originalLength, next, ok := readUIntBase128(content, offset)
		if !ok || originalLength == 0 {
			return nil, fmt.Errorf("WOFF2 table length is invalid")
		}
		offset = next
		transformVersion := flags >> 6
		transformed, valid := validWOFF2Transform(tag, transformVersion)
		if !valid {
			return nil, fmt.Errorf("WOFF2 table transform is unsupported")
		}
		transformedLength := originalLength
		if transformed {
			transformedLength, offset, ok = readUIntBase128(content, offset)
			if !ok || (tag != "loca" && transformedLength == 0) || (tag == "loca" && transformedLength != 0) {
				return nil, fmt.Errorf("WOFF2 transformed table length is invalid")
			}
		}
		decodedLength += uint64(transformedLength)
		if decodedLength > totalSFNTSize || decodedLength > maxDecodedFontBytes {
			return nil, fmt.Errorf("WOFF2 table data exceeds its decoded size")
		}
		expectedSFNTSize += (uint64(originalLength) + 3) &^ 3
		if expectedSFNTSize > maxDecodedFontBytes {
			return nil, fmt.Errorf("WOFF2 original tables exceed the decoded size limit")
		}
		directory = append(directory, woff2Table{tag: tag, originalLength: originalLength, transformedLength: transformedLength, transformed: transformed})
	}
	if expectedSFNTSize != totalSFNTSize {
		return nil, fmt.Errorf("WOFF2 declared SFNT size does not match its table directory")
	}
	if compressedSize > uint64(len(content)-offset) {
		return nil, fmt.Errorf("WOFF2 compressed payload is truncated")
	}
	compressedEnd := offset + int(compressedSize)
	if !woff2PaddingOnlyBeforeOptionalSections(content, compressedEnd) {
		return nil, fmt.Errorf("WOFF2 contains invalid data after its compressed payload")
	}
	decoded, err := io.ReadAll(io.LimitReader(brotli.NewReader(bytes.NewReader(content[offset:compressedEnd])), int64(decodedLength)+1))
	if err != nil || uint64(len(decoded)) != decodedLength {
		return nil, fmt.Errorf("WOFF2 compressed table data is invalid")
	}

	tables := make(map[string][]byte, numTables)
	hasTransformedMetrics := false
	offset = 0
	for _, table := range directory {
		end := offset + int(table.transformedLength)
		if end > len(decoded) {
			return nil, fmt.Errorf("WOFF2 decoded table data is truncated")
		}
		if !table.transformed {
			tables[table.tag] = decoded[offset:end]
		} else if table.tag == "hmtx" {
			hasTransformedMetrics = true
		}
		offset = end
	}
	if hasTransformedMetrics {
		// The bounded container checks above precede reconstruction. The maintained
		// decoder restores omitted side bearings from glyph outlines and locations.
		sfnt, err := convertWOFF2ToSFNT(content)
		if err != nil {
			return nil, fmt.Errorf("WOFF2 transformed metrics are invalid: %w", err)
		}
		return decodeSFNTTables(sfnt)
	}
	return tables, nil
}

func validWOFF2Transform(tag string, version byte) (bool, bool) {
	switch tag {
	case "glyf", "loca":
		return version == 0, version == 0 || version == 3
	case "hmtx":
		return version == 1, version == 0 || version == 1
	default:
		return false, version == 0
	}
}

func readUIntBase128(content []byte, offset int) (uint32, int, bool) {
	var result uint32
	for index := 0; index < 5; index++ {
		if offset >= len(content) {
			return 0, offset, false
		}
		value := content[offset]
		offset++
		if index == 0 && value == 0x80 {
			return 0, offset, false
		}
		if result&0xfe000000 != 0 {
			return 0, offset, false
		}
		result = result<<7 | uint32(value&0x7f)
		if value&0x80 == 0 {
			return result, offset, true
		}
	}
	return 0, offset, false
}

func validateWOFF2OptionalSections(content []byte) error {
	sections := []struct {
		offset uint32
		length uint32
		other  uint32
	}{
		{binary.BigEndian.Uint32(content[28:32]), binary.BigEndian.Uint32(content[32:36]), binary.BigEndian.Uint32(content[36:40])},
		{binary.BigEndian.Uint32(content[40:44]), binary.BigEndian.Uint32(content[44:48]), 0},
	}
	for index, section := range sections {
		if section.offset == 0 {
			if section.length != 0 || section.other != 0 {
				return fmt.Errorf("WOFF2 optional section header is inconsistent")
			}
			continue
		}
		end := uint64(section.offset) + uint64(section.length)
		if section.length == 0 || end > uint64(len(content)) || (index == 0 && (section.other == 0 || section.other > maxDecodedFontBytes)) {
			return fmt.Errorf("WOFF2 optional section is invalid")
		}
	}
	return nil
}

func woff2PaddingOnlyBeforeOptionalSections(content []byte, compressedEnd int) bool {
	firstOptional := len(content)
	for _, field := range []int{28, 40} {
		if offset := int(binary.BigEndian.Uint32(content[field : field+4])); offset > 0 && offset < firstOptional {
			firstOptional = offset
		}
	}
	if compressedEnd > firstOptional {
		return false
	}
	for _, value := range content[compressedEnd:firstOptional] {
		if value != 0 {
			return false
		}
	}
	return true
}

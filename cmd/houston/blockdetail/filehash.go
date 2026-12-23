package blockdetail

import (
	"fmt"

	"github.com/neper-stars/houston/blocks"
)

func init() {
	RegisterFormatter(blocks.FileHashBlockType, FormatFileHash)
}

// FormatFileHash provides detailed view for FileHashBlock (type 9)
// Contains registration serial number and hardware fingerprint for piracy detection.
func FormatFileHash(block blocks.Block, index int) string {
	width := DefaultWidth
	fhb, ok := block.(blocks.FileHashBlock)
	if !ok {
		return FormatGeneric(block, index)
	}

	d := fhb.DecryptedData()
	header := FormatBlockHeader(block, index, width)
	hexSection := FormatHexSection(d, width)

	var fields []string

	if len(d) < 17 {
		fields = append(fields, "(block too short)")
		fieldsSection := FormatFieldsSection(fields, width)
		return BuildOutput(header, hexSection, fieldsSection)
	}

	// Bytes 0-1: size of the order blocks
	fields = append(fields, FormatFieldRaw(0x00, 0x01, "OrdersSize",
		fmt.Sprintf("0x%02X%02X", d[1], d[0]),
		fmt.Sprintf("uint16 LE = %d (bytes of order blocks, messages excluded)", fhb.OrdersSize)))

	// Bytes 2-5: lSerial - registration serial number
	fields = append(fields, FormatFieldRaw(0x02, 0x05, "lSerial",
		fmt.Sprintf("0x%02X%02X%02X%02X", d[5], d[4], d[3], d[2]),
		fmt.Sprintf("uint32 LE = %d (registration serial)", fhb.SerialNumber)))

	// Serial validation info
	quotient := fhb.SerialNumber / 1679616 // 36^4
	validQuotients := []uint32{2, 4, 6, 18, 22}
	isValid := false
	for _, v := range validQuotients {
		if quotient == v {
			isValid = true
			break
		}
	}
	validStr := "INVALID"
	if isValid {
		validStr = "VALID"
	}
	fields = append(fields, fmt.Sprintf("           %s Validation: lSerial/36^4 = %d -> %s",
		TreeEnd, quotient, validStr))

	// Bytes 6-16: pbEnv (11 bytes - used in piracy detection)
	fields = append(fields, "")
	fields = append(fields, "── pbEnv (11 bytes, used in piracy detection) ──")
	fields = append(fields, FormatFieldRaw(0x06, 0x10, "pbEnv",
		fmt.Sprintf("0x%s", HexDumpSingleLine(d[6:17])),
		"hardware fingerprint"))

	// pbEnv components breakdown
	fields = append(fields, "")
	fields = append(fields, "── pbEnv Components ──")

	// pbEnv bytes 0-3 (block offset 6-9): Label C:
	fields = append(fields, FormatFieldRaw(0x06, 0x09, "LabelC",
		fmt.Sprintf("0x%02X%02X%02X%02X", d[9], d[8], d[7], d[6]),
		fmt.Sprintf("%q (C: volume label)", fhb.LabelC)))

	// pbEnv bytes 4-5 (block offset 10-11): C: timestamp
	fields = append(fields, FormatFieldRaw(0x0A, 0x0B, "TimestampC",
		fmt.Sprintf("0x%02X%02X", d[11], d[10]),
		fmt.Sprintf("uint16 LE = 0x%04X (C: volume date/time)", fhb.TimestampC)))

	// pbEnv bytes 6-8 (block offset 12-14): Label D:
	fields = append(fields, FormatFieldRaw(0x0C, 0x0E, "LabelD",
		fmt.Sprintf("0x%02X%02X%02X", d[14], d[13], d[12]),
		fmt.Sprintf("%q (D: volume label)", fhb.LabelD)))

	// pbEnv byte 9 (block offset 15): D: timestamp
	fields = append(fields, FormatFieldRaw(0x0F, 0x0F, "TimestampD",
		fmt.Sprintf("0x%02X", d[15]),
		fmt.Sprintf("0x%02X (D: volume date/time)", fhb.TimestampD)))

	// pbEnv byte 10 (block offset 16): Drive sizes
	fields = append(fields, FormatFieldRaw(0x10, 0x10, "DriveSizesMB",
		fmt.Sprintf("0x%02X", d[16]),
		fmt.Sprintf("%d (combined drive sizes in 100s of MB)", fhb.DriveSizesMB)))

	// Summary
	fields = append(fields, "")
	fields = append(fields, "── Summary ──")
	fields = append(fields, fmt.Sprintf("  lSerial: %d (0x%08X) - %s", fhb.SerialNumber, fhb.SerialNumber, validStr))
	fields = append(fields, fmt.Sprintf("  pbEnv[0:11]: %s", fhb.HardwareHashString()))
	fields = append(fields, "")
	fields = append(fields, "── Piracy Detection ──")
	fields = append(fields, "  Players flagged as cheaters (fCheater) if:")
	fields = append(fields, "    1. Their lSerial values match (same registration)")
	fields = append(fields, "    2. Their pbEnv[0:11] values differ (different hardware)")
	fields = append(fields, "  Consequence: Tech capped at 9, production -20%, random bad events")

	fieldsSection := FormatFieldsSection(fields, width)
	return BuildOutput(header, hexSection, fieldsSection)
}

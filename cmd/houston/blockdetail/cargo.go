package blockdetail

import (
	"fmt"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/encoding"
)

func init() {
	RegisterFormatter(blocks.ManualSmallLoadUnloadTaskBlockType, FormatManualSmallLoadUnload)
	RegisterFormatter(blocks.ManualMediumLoadUnloadTaskBlockType, FormatManualMediumLoadUnload)
	RegisterFormatter(blocks.ManualLargeLoadUnloadTaskBlockType, FormatManualLargeLoadUnload)
}

// FormatManualSmallLoadUnload provides detailed view for ManualSmallLoadUnloadTaskBlock (type 1)
func FormatManualSmallLoadUnload(block blocks.Block, index int) string {
	width := DefaultWidth
	cb, ok := block.(blocks.ManualSmallLoadUnloadTaskBlock)
	if !ok {
		return FormatGeneric(block, index)
	}

	return formatCargoTransfer(&cb.CargoTransfer, block, index, width)
}

func formatCargoTransfer(cb *blocks.CargoTransfer, block blocks.Block, index, width int) string {
	d := block.DecryptedData()
	header := FormatBlockHeader(block, index, width)
	hexSection := FormatHexSection(d, width)

	var fields []string

	if len(d) < 6 {
		fields = append(fields, "(block too short)")
		fieldsSection := FormatFieldsSection(fields, width)
		return BuildOutput(header, hexSection, fieldsSection)
	}

	// Bytes 0-1: Fleet number
	fields = append(fields, FormatFieldRaw(0x00, 0x01, "FleetNumber",
		fmt.Sprintf("0x%02X%02X", d[1], d[0]),
		fmt.Sprintf("uint16 LE = %d -> Fleet #%d", cb.FleetNumber, cb.FleetNumber+1)))

	// Bytes 2-3: Target number
	fields = append(fields, FormatFieldRaw(0x02, 0x03, "TargetNumber",
		fmt.Sprintf("0x%02X%02X", d[3], d[2]),
		fmt.Sprintf("uint16 LE = %d -> Target #%d", cb.TargetNumber, cb.TargetNumber+1)))

	// Byte 4: object types
	fields = append(fields, FormatFieldRaw(0x04, 0x04, "TaskByte",
		fmt.Sprintf("0x%02X", d[4]),
		fmt.Sprintf("target type=(d>>4)=%d (%s), source type=(d&0x0F)=%d (%s)",
			d[4]>>4, waypointTargetTypeName(int(d[4]>>4)), d[4]&0x0F, waypointTargetTypeName(int(d[4]&0x0F)))))

	// Byte 5: Cargo mask
	fields = append(fields, FormatFieldRaw(0x05, 0x05, "CargoMask",
		fmt.Sprintf("0x%02X", d[5]),
		fmt.Sprintf("0b%05b (one signed amount follows for each bit set)", d[5]&0x1F)))

	// Summary: positive amounts go to the fleet, negative ones to the target
	fields = append(fields, "")
	fields = append(fields, "── Received by the fleet (negative: given to the target) ──")
	if cb.HasIronium() {
		fields = append(fields, fmt.Sprintf("  %s Ironium: %d kT", TreeBranch, cb.Ironium))
	}
	if cb.HasBoranium() {
		fields = append(fields, fmt.Sprintf("  %s Boranium: %d kT", TreeBranch, cb.Boranium))
	}
	if cb.HasGermanium() {
		fields = append(fields, fmt.Sprintf("  %s Germanium: %d kT", TreeBranch, cb.Germanium))
	}
	if cb.HasColonists() {
		fields = append(fields, fmt.Sprintf("  %s Colonists: %d kT", TreeBranch, cb.Colonists))
	}
	if cb.HasFuel() {
		fields = append(fields, fmt.Sprintf("  %s Fuel: %d mg", TreeBranch, cb.Fuel))
	}

	fieldsSection := FormatFieldsSection(fields, width)
	return BuildOutput(header, hexSection, fieldsSection)
}

// FormatManualMediumLoadUnload provides detailed view for ManualMediumLoadUnloadTaskBlock (type 2)
func FormatManualMediumLoadUnload(block blocks.Block, index int) string {
	width := DefaultWidth
	cb, ok := block.(blocks.ManualMediumLoadUnloadTaskBlock)
	if !ok {
		return FormatGeneric(block, index)
	}

	return formatCargoTransfer(&cb.CargoTransfer, block, index, width)
}

// FormatManualLargeLoadUnload provides detailed view for ManualLargeLoadUnloadTaskBlock (type 25)
func FormatManualLargeLoadUnload(block blocks.Block, index int) string {
	width := DefaultWidth
	cb, ok := block.(blocks.ManualLargeLoadUnloadTaskBlock)
	if !ok {
		return FormatGeneric(block, index)
	}

	d := cb.DecryptedData()
	header := FormatBlockHeader(block, index, width)
	hexSection := FormatHexSection(d, width)

	var fields []string

	if len(d) < 4 {
		fields = append(fields, "(block too short)")
		fieldsSection := FormatFieldsSection(fields, width)
		return BuildOutput(header, hexSection, fieldsSection)
	}

	// Structure not fully documented - show what we can infer
	fields = append(fields, "── Raw Data (structure partially documented) ──")

	// Bytes 0-1: Fleet number (likely same format as small)
	fleetNum := int(encoding.Read16(d, 0))
	fields = append(fields, FormatFieldRaw(0x00, 0x01, "FleetNumber",
		fmt.Sprintf("0x%02X%02X", d[1], d[0]),
		fmt.Sprintf("uint16 LE = %d -> Fleet #%d", fleetNum, fleetNum+1)))

	// Bytes 2-3: Target number (likely same format as small)
	if len(d) >= 4 {
		targetNum := int(encoding.Read16(d, 2))
		fields = append(fields, FormatFieldRaw(0x02, 0x03, "TargetNumber",
			fmt.Sprintf("0x%02X%02X", d[3], d[2]),
			fmt.Sprintf("uint16 LE = %d -> Target #%d", targetNum, targetNum+1)))
	}

	// Remaining bytes - show raw with annotations
	if len(d) > 4 {
		fields = append(fields, "")
		fields = append(fields, "── Additional Data ──")
		// Byte 4: likely task/flags
		if len(d) > 4 {
			fields = append(fields, FormatFieldRaw(0x04, 0x04, "TaskByte",
				fmt.Sprintf("0x%02X", d[4]),
				"likely flags/direction"))
		}
		// Byte 5: likely cargo mask
		if len(d) > 5 {
			fields = append(fields, FormatFieldRaw(0x05, 0x05, "CargoMask",
				fmt.Sprintf("0x%02X", d[5]),
				"likely cargo type bitmask"))
		}
		// Remaining bytes: cargo amounts (likely int32 each for large transfers)
		for i := 6; i+3 < len(d); i += 4 {
			val := int(int32(encoding.Read32(d, i))) //nolint:gosec // intentional signed conversion for cargo values
			cargoName := "Unknown"
			switch (i - 6) / 4 {
			case 0:
				cargoName = "Ironium"
			case 1:
				cargoName = "Boranium"
			case 2:
				cargoName = "Germanium"
			case 3:
				cargoName = "Colonists"
			}
			fields = append(fields, FormatFieldRaw(i, i+3, cargoName,
				fmt.Sprintf("0x%02X%02X%02X%02X", d[i+3], d[i+2], d[i+1], d[i]),
				fmt.Sprintf("int32 LE = %d kT", val)))
		}
	}

	// Summary
	fields = append(fields, "")
	fields = append(fields, "── Info ──")
	fields = append(fields, "  Purpose: Large cargo transfer (int32 amounts)")
	fields = append(fields, "  Structure: Partially documented")
	fields = append(fields, fmt.Sprintf("  Size: %d bytes", len(d)))

	fieldsSection := FormatFieldsSection(fields, width)
	return BuildOutput(header, hexSection, fieldsSection)
}

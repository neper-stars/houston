package blockdetail

import (
	"fmt"

	"github.com/neper-stars/houston/blocks"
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

	return formatCargoTransfer(&cb.CargoTransfer, block, index, width)
}

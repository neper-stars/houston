package store

import (
	"strings"
	"time"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/parser"
)

// FileSourceType indicates the type of Stars! file.
type FileSourceType int

const (
	SourceTypeUnknown FileSourceType = iota
	SourceTypeMFile                  // Game state file (.m*)
	SourceTypeXFile                  // Orders file (.x*)
	SourceTypeHFile                  // History file (.h*)
	SourceTypeXYFile                 // Universe file (.xy)
	SourceTypeRFile                  // Race file (.r*)
	SourceTypeHSTFile                // Host file (.hst)
)

// String returns a human-readable source type name.
func (t FileSourceType) String() string {
	switch t {
	case SourceTypeMFile:
		return "M-File"
	case SourceTypeXFile:
		return "X-File"
	case SourceTypeHFile:
		return "H-File"
	case SourceTypeXYFile:
		return "XY-File"
	case SourceTypeRFile:
		return "R-File"
	case SourceTypeHSTFile:
		return "HST-File"
	default:
		return "Unknown"
	}
}

// FileSource tracks where data came from. A turn file holds several years when the player missed
// some: the last one, that Turn, Header and Blocks describe, comes after those in Earlier.
type FileSource struct {
	ID          string         // Unique identifier (filename or custom ID)
	Type        FileSourceType // M, X, or H file
	PlayerIndex int            // Player index (0-15) from file header
	Turn        uint16         // Turn number
	GameID      uint32         // Game ID (for validation)
	RawData     []byte         // Original file bytes (preserved for re-parsing)
	Blocks      []blocks.Block // Parsed blocks
	Header      *blocks.FileHeader
	AddedAt     time.Time // When this source was added

	Earlier     []*FileSource // The years before the last one, oldest first
	earlierSize int           // Bytes of RawData before the last year
}

// DetectFileType determines the file type from the filename.
func DetectFileType(filename string) FileSourceType {
	lower := strings.ToLower(filename)

	// Check for .xy and .hst first (before .x* and .h* checks)
	if strings.HasSuffix(lower, ".xy") {
		return SourceTypeXYFile
	}
	if strings.HasSuffix(lower, ".hst") {
		return SourceTypeHSTFile
	}

	// Check for .m*, .x*, .h*, .r* patterns
	for i := len(lower) - 1; i >= 0; i-- {
		if lower[i] == '.' {
			if i+1 < len(lower) {
				switch lower[i+1] {
				case 'm':
					return SourceTypeMFile
				case 'x':
					return SourceTypeXFile
				case 'h':
					return SourceTypeHFile
				case 'r':
					return SourceTypeRFile
				}
			}
			break
		}
	}

	return SourceTypeUnknown
}

// ParseSource parses raw file data into a FileSource.
func ParseSource(id string, data []byte) (*FileSource, error) {
	source := &FileSource{ID: id, Type: DetectFileType(id), RawData: data, AddedAt: time.Now()}
	if err := source.Reparse(); err != nil {
		return nil, err
	}
	return source, nil
}

// Reparse re-parses the raw data. Useful after format understanding improves.
func (fs *FileSource) Reparse() error {
	blockList, err := parser.FileData(fs.RawData).BlockList()
	if err != nil {
		return err
	}
	fs.Earlier, fs.earlierSize = nil, 0
	if fs.Type == SourceTypeMFile {
		start, size := 0, 0
		for i, block := range blockList {
			if _, ok := block.(blocks.FileHeader); ok && i > 0 {
				year := &FileSource{ID: fs.ID, Type: fs.Type, RawData: fs.RawData[fs.earlierSize:size], AddedAt: fs.AddedAt}
				year.setBlocks(blockList[start:i])
				fs.Earlier = append(fs.Earlier, year)
				start, fs.earlierSize = i, size
			}
			size += 2 + int(block.BlockSize())
		}
		blockList = blockList[start:]
	}
	fs.setBlocks(blockList)
	return nil
}

func (fs *FileSource) setBlocks(list []blocks.Block) {
	fs.Blocks = list
	for _, block := range list {
		if fh, ok := block.(blocks.FileHeader); ok {
			fs.Header = &fh
			fs.PlayerIndex = fh.PlayerIndex()
			fs.Turn = fh.Turn
			fs.GameID = fh.GameID
			return
		}
	}
}

// Package cwf compression utilities for storage optimization.
//
// Provides Brotli compression and binary encoding for CWF data.
// Achieves additional 70-85% storage reduction on top of CWF's token savings.
// Brotli offers superior compression compared to gzip, especially for text.
package cwf

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"

	"github.com/andybalholm/brotli"
)

// Compression levels
const (
	CompressionNone      = 0
	CompressionBrotli    = 1 // Brotli compression (superior to gzip)
	CompressionBinary    = 2 // Binary format (not compressed, but efficient)
	CompressionBinBrotli = 3 // Binary + Brotli (maximum compression)
)

// Magic bytes for format detection
var (
	MagicBinary    = []byte{0xCF, 0xBB} // CWF Binary
	MagicBinBrotli = []byte{0xCF, 0xBD} // CWF Binary+Brotli
)

// CompressedCWF wraps CWF data with compression metadata
type CompressedCWF struct {
	Version     uint8
	Compression uint8
	Data        []byte
}

// Compress compresses CWF text using Brotli (quality 11 - best compression)
// Use CompressFast for lower latency in real-time scenarios.
func Compress(cwf string) ([]byte, error) {
	return compressWithLevel(cwf, brotli.BestCompression)
}

// CompressFast compresses CWF text using Brotli (quality 4 - fast)
// ~10x faster than Compress with ~15% larger output.
func CompressFast(cwf string) ([]byte, error) {
	return compressWithLevel(cwf, 4)
}

func compressWithLevel(cwf string, level int) ([]byte, error) {
	var buf bytes.Buffer
	bw := brotli.NewWriterLevel(&buf, level)

	if _, err := bw.Write([]byte(cwf)); err != nil {
		bw.Close()
		return nil, err
	}

	if err := bw.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// Decompress decompresses Brotli CWF data
func Decompress(data []byte) (string, error) {
	br := brotli.NewReader(bytes.NewReader(data))

	result, err := io.ReadAll(br)
	if err != nil {
		return "", err
	}

	return string(result), nil
}

// BinaryEntry represents a CWF entry in binary format
type BinaryEntry struct {
	TypeCode         uint8
	StatusCode       uint8
	Confidence       uint16 // Fixed point: value * 1000
	ContentLength    uint16
	Content          string
	ChallengeType    string
	ChallengeTypeLen uint8
}

// Type code mappings for binary format
const (
	BinTypeSession    uint8 = 0
	BinTypeBaseline   uint8 = 1
	BinTypeHypothesis uint8 = 2
	BinTypeAssumption uint8 = 3
	BinTypeAIPrompt   uint8 = 4
	BinTypeAIResponse uint8 = 5
	BinTypeChallenge  uint8 = 6
	BinTypeReflection uint8 = 7
	BinTypeRevision   uint8 = 8
	BinTypeSynthesis  uint8 = 9
	BinTypeSimilar    uint8 = 10
	BinTypeMemory     uint8 = 11
)

// Status code mappings for binary format
const (
	BinStatusUnverified   uint8 = 0
	BinStatusSupported    uint8 = 1
	BinStatusContradicted uint8 = 2
	BinStatusQuestioned   uint8 = 3
)

// entryTypeToBin maps EntryType to binary code
var entryTypeToBin = map[EntryType]uint8{
	EntryTypeBaseline:   BinTypeBaseline,
	EntryTypeHypothesis: BinTypeHypothesis,
	EntryTypeAssumption: BinTypeAssumption,
	EntryTypeAIPrompt:   BinTypeAIPrompt,
	EntryTypeAIResponse: BinTypeAIResponse,
	EntryTypeChallenge:  BinTypeChallenge,
	EntryTypeReflection: BinTypeReflection,
	EntryTypeRevision:   BinTypeRevision,
	EntryTypeSynthesis:  BinTypeSynthesis,
}

// binToEntryType maps binary code to EntryType
var binToEntryType = map[uint8]EntryType{
	BinTypeBaseline:   EntryTypeBaseline,
	BinTypeHypothesis: EntryTypeHypothesis,
	BinTypeAssumption: EntryTypeAssumption,
	BinTypeAIPrompt:   EntryTypeAIPrompt,
	BinTypeAIResponse: EntryTypeAIResponse,
	BinTypeChallenge:  EntryTypeChallenge,
	BinTypeReflection: EntryTypeReflection,
	BinTypeRevision:   EntryTypeRevision,
	BinTypeSynthesis:  EntryTypeSynthesis,
}

// statusToBin maps AssumptionStatus to binary code
var statusToBin = map[AssumptionStatus]uint8{
	AssumptionUnverified:   BinStatusUnverified,
	AssumptionSupported:    BinStatusSupported,
	AssumptionContradicted: BinStatusContradicted,
	AssumptionQuestioned:   BinStatusQuestioned,
}

// binToStatus maps binary code to AssumptionStatus
var binToStatus = map[uint8]AssumptionStatus{
	BinStatusUnverified:   AssumptionUnverified,
	BinStatusSupported:    AssumptionSupported,
	BinStatusContradicted: AssumptionContradicted,
	BinStatusQuestioned:   AssumptionQuestioned,
}

// EncodeBinary encodes session and entries to binary format
// Format:
//
//	[2 bytes magic][1 byte version][1 byte entry count]
//	[Session: 1 byte type | 2 bytes title_len | title | 2 bytes type_len | type | 2 bytes purpose_len | purpose]
//	[Entry: 1 byte type | 1 byte status | 2 bytes confidence | 2 bytes content_len | content | 1 byte challenge_type_len | challenge_type]
func EncodeBinary(session Session, entries []Entry) ([]byte, error) {
	var buf bytes.Buffer

	// Magic bytes
	buf.Write(MagicBinary)

	// Version
	buf.WriteByte(1)

	// Entry count (max 255)
	entryCount := len(entries)
	if entryCount > 255 {
		entryCount = 255
	}
	buf.WriteByte(uint8(entryCount))

	// Session
	buf.WriteByte(BinTypeSession)
	if err := writeString(&buf, session.Title); err != nil {
		return nil, err
	}
	if err := writeString(&buf, session.SessionType); err != nil {
		return nil, err
	}
	if err := writeString(&buf, session.Purpose); err != nil {
		return nil, err
	}

	// Entries
	for i, entry := range entries {
		if i >= 255 {
			break
		}

		typeCode, ok := entryTypeToBin[entry.Type]
		if !ok {
			continue
		}
		buf.WriteByte(typeCode)

		// Status code (for assumptions)
		statusCode := statusToBin[entry.AssumptionStatus]
		buf.WriteByte(statusCode)

		// Confidence as fixed point (0-1000)
		conf := uint16(entry.Confidence * 1000)
		if err := binary.Write(&buf, binary.LittleEndian, conf); err != nil {
			return nil, err
		}

		// Content
		content := entry.ContentCompact
		if content == "" {
			content = entry.Content
		}
		if err := writeString(&buf, content); err != nil {
			return nil, err
		}

		// Challenge type (for challenges)
		if err := writeString(&buf, entry.ChallengeType); err != nil {
			return nil, err
		}
	}

	return buf.Bytes(), nil
}

// DecodeBinary decodes binary format back to session and entries
func DecodeBinary(data []byte) (Session, []Entry, error) {
	var session Session
	var entries []Entry

	if len(data) < 4 {
		return session, entries, errors.New("data too short")
	}

	// Check magic
	if !bytes.Equal(data[:2], MagicBinary) {
		return session, entries, errors.New("invalid magic bytes")
	}

	buf := bytes.NewReader(data[2:])

	// Version
	version, err := buf.ReadByte()
	if err != nil {
		return session, entries, err
	}
	if version != 1 {
		return session, entries, errors.New("unsupported version")
	}

	// Entry count
	entryCount, err := buf.ReadByte()
	if err != nil {
		return session, entries, err
	}

	// Session
	sessionType, err := buf.ReadByte()
	if err != nil {
		return session, entries, err
	}
	if sessionType != BinTypeSession {
		return session, entries, errors.New("expected session record")
	}

	session.Title, err = readString(buf)
	if err != nil {
		return session, entries, err
	}
	session.SessionType, err = readString(buf)
	if err != nil {
		return session, entries, err
	}
	session.Purpose, err = readString(buf)
	if err != nil {
		return session, entries, err
	}

	// Entries
	entries = make([]Entry, 0, entryCount)
	for i := 0; i < int(entryCount); i++ {
		typeCode, err := buf.ReadByte()
		if err != nil {
			if err == io.EOF {
				break
			}
			return session, entries, err
		}

		entry := Entry{
			Type: binToEntryType[typeCode],
		}

		// Status (only meaningful for assumptions)
		statusCode, err := buf.ReadByte()
		if err != nil {
			return session, entries, err
		}
		// Only set status for assumption entries
		if entry.Type == EntryTypeAssumption {
			entry.AssumptionStatus = binToStatus[statusCode]
		}

		// Confidence
		var conf uint16
		if err := binary.Read(buf, binary.LittleEndian, &conf); err != nil {
			return session, entries, err
		}
		entry.Confidence = float64(conf) / 1000.0

		// Content
		entry.Content, err = readString(buf)
		if err != nil {
			return session, entries, err
		}

		// Challenge type
		entry.ChallengeType, err = readString(buf)
		if err != nil {
			return session, entries, err
		}

		entries = append(entries, entry)
	}

	return session, entries, nil
}

// EncodeBinaryCompressed encodes to binary and then Brotli compresses (best compression)
// Use EncodeBinaryCompressedFast for lower latency in real-time scenarios.
func EncodeBinaryCompressed(session Session, entries []Entry) ([]byte, error) {
	return encodeBinaryCompressedLevel(session, entries, brotli.BestCompression)
}

// EncodeBinaryCompressedFast encodes to binary and then Brotli compresses (fast mode)
// ~10x faster than EncodeBinaryCompressed with ~15% larger output.
func EncodeBinaryCompressedFast(session Session, entries []Entry) ([]byte, error) {
	return encodeBinaryCompressedLevel(session, entries, 4)
}

func encodeBinaryCompressedLevel(session Session, entries []Entry, level int) ([]byte, error) {
	binData, err := EncodeBinary(session, entries)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	buf.Write(MagicBinBrotli)

	bw := brotli.NewWriterLevel(&buf, level)

	// Skip magic bytes in compressed data
	if _, err := bw.Write(binData[2:]); err != nil {
		bw.Close()
		return nil, err
	}

	if err := bw.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// DecodeBinaryCompressed decompresses and decodes binary+Brotli format
func DecodeBinaryCompressed(data []byte) (Session, []Entry, error) {
	var session Session
	var entries []Entry

	if len(data) < 2 {
		return session, entries, errors.New("data too short")
	}

	// Check magic
	if !bytes.Equal(data[:2], MagicBinBrotli) {
		return session, entries, errors.New("invalid magic bytes for binary+brotli")
	}

	br := brotli.NewReader(bytes.NewReader(data[2:]))

	decompressed, err := io.ReadAll(br)
	if err != nil {
		return session, entries, err
	}

	// Reconstruct with magic bytes
	fullData := append(MagicBinary, decompressed...)
	return DecodeBinary(fullData)
}

// Helper functions
func writeString(buf *bytes.Buffer, s string) error {
	if len(s) > 65535 {
		s = s[:65535]
	}
	if err := binary.Write(buf, binary.LittleEndian, uint16(len(s))); err != nil {
		return err
	}
	buf.WriteString(s)
	return nil
}

func readString(buf *bytes.Reader) (string, error) {
	var length uint16
	if err := binary.Read(buf, binary.LittleEndian, &length); err != nil {
		return "", err
	}
	data := make([]byte, length)
	if _, err := io.ReadFull(buf, data); err != nil {
		return "", err
	}
	return string(data), nil
}

// CompressionStats holds compression statistics
type CompressionStats struct {
	OriginalSize        int
	TextCWFSize         int
	BrotliSize          int
	BinarySize          int
	BinaryBrotliSize    int
	TextSavingsRatio    float64 // vs original
	BrotliSavingsRatio  float64 // vs text CWF
	BinarySavingsRatio  float64 // vs text CWF
	TotalSavingsRatio   float64 // binary+brotli vs original
}

// CalculateCompressionStats calculates storage savings for different formats
func CalculateCompressionStats(session Session, entries []Entry, originalJSON string) (*CompressionStats, error) {
	builder := NewBuilder(DefaultConfig())
	textCWF := builder.Build(session, entries)

	brotliData, err := Compress(textCWF)
	if err != nil {
		return nil, err
	}

	binaryData, err := EncodeBinary(session, entries)
	if err != nil {
		return nil, err
	}

	binaryBrotliData, err := EncodeBinaryCompressed(session, entries)
	if err != nil {
		return nil, err
	}

	stats := &CompressionStats{
		OriginalSize:     len(originalJSON),
		TextCWFSize:      len(textCWF),
		BrotliSize:       len(brotliData),
		BinarySize:       len(binaryData),
		BinaryBrotliSize: len(binaryBrotliData),
	}

	if stats.OriginalSize > 0 {
		stats.TextSavingsRatio = 1.0 - float64(stats.TextCWFSize)/float64(stats.OriginalSize)
		stats.TotalSavingsRatio = 1.0 - float64(stats.BinaryBrotliSize)/float64(stats.OriginalSize)
	}

	if stats.TextCWFSize > 0 {
		stats.BrotliSavingsRatio = 1.0 - float64(stats.BrotliSize)/float64(stats.TextCWFSize)
		stats.BinarySavingsRatio = 1.0 - float64(stats.BinarySize)/float64(stats.TextCWFSize)
	}

	return stats, nil
}

// RoundFloat rounds a float to specified decimal places (for testing precision)
func RoundFloat(val float64, precision int) float64 {
	ratio := math.Pow(10, float64(precision))
	return math.Round(val*ratio) / ratio
}

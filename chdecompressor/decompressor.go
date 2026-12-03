package chdecompressor

import (
	"errors"
	"fmt"
	"io"

	"github.com/klauspost/compress/zstd"
	"github.com/pierrec/lz4/v4"
)

// MaxBlockSize is the largest block ClickHouse itself accepts (DBMS_MAX_COMPRESSED_SIZE).
const MaxBlockSize = 1 << 30

// ErrBlockTooBig is returned for a block above the max block size of the Reader.
var ErrBlockTooBig = errors.New("block is too big")

// headerSize is the size of the block header, which is counted in the compressed size.
const headerSize = 9

// Reader reads clickhouse compressed stream.
// See https://github.com/yandex/ClickHouse/blob/ae8783aee3ef982b6eb7e1721dac4cb3ce73f0fe/dbms/src/IO/CompressedStream.h
type Reader struct {
	src          io.Reader
	data         []byte
	scratch      []byte
	maxBlockSize uint32
	zstd         *zstd.Decoder
}

// NewReader returns new clickhouse compressed stream reader reading from src.
//
// Blocks larger than maxBlockSize, compressed or decompressed, are rejected:
// the sizes are set by the client, so they must not be trusted for allocations.
func NewReader(src io.Reader, maxBlockSize uint32) *Reader {
	return &Reader{
		src:          src,
		scratch:      make([]byte, 16),
		maxBlockSize: maxBlockSize,
	}
}

// Read reads up to len(buf) bytes from clickhouse compressed stream.
func (r *Reader) Read(buf []byte) (int, error) {
	// exhaust remaining data from previous Read()
	if len(r.data) == 0 {
		if err := r.readNextBlock(); err != nil {
			return 0, err
		}
	}

	n := copy(buf, r.data)
	r.data = r.data[n:]
	return n, nil
}

func (r *Reader) readNextBlock() error {
	// Skip checksum
	if _, err := io.ReadFull(r.src, r.scratch[:16]); err != nil {
		if errors.Is(err, io.EOF) {
			return io.EOF
		}
		return fmt.Errorf("cannot read checksum: %w", err)
	}

	// Read compression type
	if _, err := io.ReadFull(r.src, r.scratch[:1]); err != nil {
		return fmt.Errorf("cannot read compression type: %w", err)
	}
	compressionType := r.scratch[0]

	// Read compressed size
	compressedSize, err := r.readUint32()
	if err != nil {
		return fmt.Errorf("cannot read compressed size: %w", err)
	}

	// Read decompressed size
	decompressedSize, err := r.readUint32()
	if err != nil {
		return fmt.Errorf("cannot read decompressed size: %w", err)
	}

	// Read compressed block
	block, err := r.readBlock(compressedSize, decompressedSize)
	if err != nil {
		return fmt.Errorf("cannot read compressed block: %w", err)
	}

	// Decompress block
	if err := r.decompressBlock(block, compressionType, decompressedSize); err != nil {
		return err
	}

	return nil
}

// readBlock checks the sizes declared by the block header and reads the compressed block.
func (r *Reader) readBlock(compressedSize, decompressedSize uint32) ([]byte, error) {
	if compressedSize < headerSize {
		return nil, fmt.Errorf("invalid compressed size %d", compressedSize)
	}
	compressedSize -= headerSize
	if compressedSize > r.maxBlockSize || decompressedSize > r.maxBlockSize {
		return nil, fmt.Errorf("%w: compressed size %d, decompressed size %d, max block size %d",
			ErrBlockTooBig, compressedSize, decompressedSize, r.maxBlockSize)
	}

	// The block grows with the data received instead of being allocated upfront,
	// since the stream may be shorter than declared.
	block, err := io.ReadAll(io.LimitReader(r.src, int64(compressedSize)))
	if err == nil && len(block) < int(compressedSize) {
		err = io.ErrUnexpectedEOF
	}
	return block, err
}

func (r *Reader) decompressBlock(block []byte, compressionType byte, decompressedSize uint32) error {
	var err error

	switch compressionType {
	case noneType:
		r.data = block
	case lz4Type:
		// lz4 cannot expand data more than 255 times.
		if uint64(decompressedSize) > 255*uint64(len(block)) {
			return fmt.Errorf("cannot decompress lz4 block: decompressed size %d is too big for %d compressed bytes",
				decompressedSize, len(block))
		}
		r.data = make([]byte, decompressedSize)
		if _, err := lz4.UncompressBlock(block, r.data); err != nil {
			return fmt.Errorf("cannot decompress lz4 block: %w", err)
		}
	case zstdType:
		r.data, err = r.decodeZstd(block)
		if err != nil {
			return fmt.Errorf("cannot decompress zstd block: %w", err)
		}
	default:
		return fmt.Errorf("unknown compressionType: %X", compressionType)
	}

	return nil
}

func (r *Reader) decodeZstd(block []byte) ([]byte, error) {
	if r.zstd == nil {
		var err error
		r.zstd, err = zstd.NewReader(nil, zstd.WithDecoderMaxMemory(uint64(r.maxBlockSize)))
		if err != nil {
			return nil, fmt.Errorf("cannot create zstd decoder: %w", err)
		}
	}
	data, err := r.zstd.DecodeAll(block, nil)
	if errors.Is(err, zstd.ErrDecoderSizeExceeded) {
		err = ErrBlockTooBig
	}
	return data, err
}

const (
	noneType = 0x02
	lz4Type  = 0x82
	zstdType = 0x90
)

func (r *Reader) readUint32() (uint32, error) {
	b := r.scratch[:4]
	_, err := io.ReadFull(r.src, b)
	if err != nil {
		return 0, err
	}
	n := uint32(b[0]) | (uint32(b[1]) << 8) | (uint32(b[2]) << 16) | (uint32(b[3]) << 24)
	return n, nil
}

package parquet

import (
	"encoding/binary"
	"hash/crc32"
)

// codec is how the pages are compressed.
//
// Every one of them has a way to store bytes as they are, and that is the only
// one written here. Bytes that really shrink would shrink by another number for
// every seed, and the size of a page has to be known before the page is made.
type codec struct {
	// number is the name of the codec in the file.
	number int64
	// size is what append makes of a page of raw bytes.
	size   func(raw int64) int64
	append func(dst, raw []byte) []byte
}

// The values of compression.
const (
	noCompression = "none"
	snappy        = "snappy"
	gzip          = "gzip"
	zstd          = "zstd"
)

var codecs = map[string]codec{
	noCompression: {number: 0, size: func(raw int64) int64 { return raw }, append: func(dst, raw []byte) []byte { return append(dst, raw...) }},
	snappy:        {number: 1, size: snappySize, append: appendSnappy},
	gzip:          {number: 2, size: gzipSize, append: appendGzip},
	zstd:          {number: 6, size: zstdSize, append: appendZstd},
}

// blocksOf is how many blocks of this size hold the bytes. There is always one,
// because a page of no bytes needs a block that says it is the last.
func blocksOf(raw, block int64) int64 { return max(1, (raw+block-1)/block) }

// each calls add with every block of raw, and tells it which one is the last.
func each(raw []byte, block int, add func(part []byte, last bool)) {
	for len(raw) > block {
		add(raw[:block], false)
		raw = raw[block:]
	}
	add(raw, true)
}

// A literal of snappy that states its length in two bytes holds this much.
const snappyBlock = 1 << 16

func snappySize(raw int64) int64 {
	n := int64(len(binary.AppendUvarint(nil, uint64(raw)))) + raw
	if raw > 0 {
		n += 3 * blocksOf(raw, snappyBlock)
	}
	return n
}

func appendSnappy(dst, raw []byte) []byte {
	dst = binary.AppendUvarint(dst, uint64(len(raw)))
	if len(raw) == 0 {
		return dst
	}
	each(raw, snappyBlock, func(part []byte, _ bool) {
		// 61 in the upper bits is a literal with a length of two bytes, which is
		// one less than the bytes there are.
		dst = binary.LittleEndian.AppendUint16(append(dst, 61<<2), uint16(len(part)-1))
		dst = append(dst, part...)
	})
	return dst
}

// A stored block of deflate states its length in two bytes.
const (
	deflateBlock  = 1<<16 - 1
	gzipAround    = 10 + 8
	deflateHeader = 5
)

func gzipSize(raw int64) int64 {
	return gzipAround + raw + deflateHeader*blocksOf(raw, deflateBlock)
}

func appendGzip(dst, raw []byte) []byte {
	// No name, no time and an unknown system, so the bytes depend on the page
	// alone.
	dst = append(dst, 0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 255)
	each(raw, deflateBlock, func(part []byte, last bool) {
		n := uint16(len(part))
		dst = append(dst, flag(last))
		dst = binary.LittleEndian.AppendUint16(binary.LittleEndian.AppendUint16(dst, n), ^n)
		dst = append(dst, part...)
	})
	return binary.LittleEndian.AppendUint32(binary.LittleEndian.AppendUint32(dst, crc32.ChecksumIEEE(raw)), uint32(len(raw)))
}

func flag(on bool) byte {
	if on {
		return 1
	}
	return 0
}

// A block of zstd holds at most this much.
const (
	zstdBlock  = 128 << 10
	zstdAround = 4 + 1 + 4
	zstdHeader = 3
)

func zstdSize(raw int64) int64 { return zstdAround + raw + zstdHeader*blocksOf(raw, zstdBlock) }

func appendZstd(dst, raw []byte) []byte {
	// The magic number, then a frame that is one segment and states its size in
	// four bytes.
	dst = binary.LittleEndian.AppendUint32(append(dst, 0x28, 0xb5, 0x2f, 0xfd, 0xa0), uint32(len(raw)))
	each(raw, zstdBlock, func(part []byte, last bool) {
		// The length stands above the flag of the last block and two bits of its
		// kind, which are zero for bytes as they are.
		head := uint32(len(part))<<3 | uint32(flag(last))
		dst = append(dst, byte(head), byte(head>>8), byte(head>>16))
		dst = append(dst, part...)
	})
	return dst
}

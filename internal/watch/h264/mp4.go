package h264

import (
	"bufio"
	"encoding/binary"
	"io"
)

// readBoxes cuts an MP4 byte stream into top-level boxes (size, type, payload) and calls f with each whole box. It stops
// when r ends, a box is larger than max or f returns false.
func readBoxes(r io.Reader, max int, f func(typ string, box []byte) bool) {
	br := bufio.NewReaderSize(r, 64<<10)
	var hdr [8]byte
	for {
		if _, err := io.ReadFull(br, hdr[:]); err != nil {
			return
		}
		size := int(binary.BigEndian.Uint32(hdr[:4]))
		if size < 8 || size > max { // 64-bit and to-the-end sizes never appear in a live fragmented stream
			return
		}
		box := make([]byte, size)
		copy(box, hdr[:])
		if _, err := io.ReadFull(br, box[8:]); err != nil {
			return
		}
		if !f(string(hdr[4:8]), box) {
			return
		}
	}
}

// readChunks passes a byte stream on in pieces of n bytes (a multiple of the 188-byte TS packet).
func readChunks(r io.Reader, n int, f func([]byte) bool) {
	br := bufio.NewReaderSize(r, 64<<10)
	for {
		b := make([]byte, n)
		if _, err := io.ReadFull(br, b); err != nil {
			return
		}
		if !f(b) {
			return
		}
	}
}

// isKeyFragment reports whether the moof box carries a trun whose first sample is a sync sample (keyframe). It reads the
// trun first_sample_flags if present, else the first sample's flags, else tfhd default flags (sample_depends_on == 2 means
// "depends on others", bit 16 is the non-sync flag). U for exotic muxers; ffmpeg's mp4 muxer was checked on the worker host.
func isKeyFragment(moof []byte) bool {
	tfhdDefault, haveDefault := uint32(0), false
	var walk func(b []byte)
	key, found := false, false
	walk = func(b []byte) {
		for len(b) >= 8 && !found {
			sz := int(binary.BigEndian.Uint32(b[:4]))
			if sz < 8 || sz > len(b) {
				return
			}
			typ, body := string(b[4:8]), b[8:sz]
			switch typ {
			case "traf":
				walk(body)
			case "tfhd":
				if len(body) >= 8 {
					fl := binary.BigEndian.Uint32(body[:4]) & 0xffffff
					p := 8
					for _, bit := range []uint32{0x1, 0x2, 0x8, 0x10} { // base offset, sample desc, duration, size
						if fl&bit != 0 {
							if bit == 0x1 {
								p += 8
							} else {
								p += 4
							}
						}
					}
					if fl&0x20 != 0 && len(body) >= p+4 {
						tfhdDefault, haveDefault = binary.BigEndian.Uint32(body[p:p+4]), true
					}
				}
			case "trun":
				if len(body) >= 8 {
					fl := binary.BigEndian.Uint32(body[:4]) & 0xffffff
					p := 8
					if fl&0x1 != 0 {
						p += 4
					}
					var flags uint32
					have := false
					if fl&0x4 != 0 && len(body) >= p+4 {
						flags, have = binary.BigEndian.Uint32(body[p:p+4]), true
					} else if fl&0x400 != 0 {
						q := p
						for _, bit := range []uint32{0x100, 0x200} { // duration, size precede flags
							if fl&bit != 0 {
								q += 4
							}
						}
						if len(body) >= q+4 {
							flags, have = binary.BigEndian.Uint32(body[q:q+4]), true
						}
					} else if haveDefault {
						flags, have = tfhdDefault, true
					}
					key, found = have && flags&0x10000 == 0, true
				}
			}
			b = b[sz:]
		}
	}
	if len(moof) > 8 {
		walk(moof[8:])
	}
	return key
}

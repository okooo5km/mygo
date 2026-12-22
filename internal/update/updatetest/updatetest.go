// Package updatetest makes what the tests of updates install: apps that say
// their version where `mygo build` writes it.
package updatetest

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"unicode/utf16"
)

// InfoPlist returns the Info.plist of a macOS app bundle of version.
func InfoPlist(version string) []byte {
	return fmt.Appendf(nil, `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleDocumentTypes</key>
	<array>
		<dict>
			<key>CFBundleShortVersionString</key>
			<string>77.0.0</string>
		</dict>
	</array>
	<key>CFBundleName</key>
	<string>CFBundleShortVersionString</string>
	<key>CFBundleShortVersionString</key>
	<string>%s</string>
	<key>NSHighResolutionCapable</key>
	<true/>
</dict>
</plist>
`, version)
}

// Exe returns a Windows executable that is nothing but its headers and a
// version resource with these strings, in pairs of a name and a value.
func Exe(strs ...string) []byte {
	const rva, headers = 0x1000, 0x200
	le := binary.LittleEndian
	res := versionInfo(strs)

	// The resource directories: type 16, name 1, en-US, then the data's entry.
	section := make([]byte, 88)
	for i, id := range []uint32{16, 1, 0x409} {
		at := 24 * i
		le.PutUint16(section[at+14:], 1)
		le.PutUint32(section[at+16:], id)
		next := uint32(at + 24)
		if i < 2 {
			next |= 1 << 31
		}
		le.PutUint32(section[at+20:], next)
	}
	le.PutUint32(section[72:], rva+uint32(len(section)))
	le.PutUint32(section[76:], uint32(len(res)))
	section = append(section, res...)

	var b bytes.Buffer
	dos := make([]byte, 64)
	copy(dos, "MZ")
	le.PutUint32(dos[0x3c:], 64)
	b.Write(dos)
	b.WriteString("PE\x00\x00")
	_ = binary.Write(&b, le, []uint16{0x8664, 1, 0, 0, 0, 0, 0, 0, 240, 0x22}) // amd64, one section
	optional := make([]byte, 240)
	le.PutUint16(optional, 0x20b)
	le.PutUint32(optional[108:], 16) // NumberOfRvaAndSizes
	le.PutUint32(optional[112+8*2:], rva)
	le.PutUint32(optional[116+8*2:], uint32(len(section)))
	b.Write(optional)
	b.WriteString(".rsrc\x00\x00\x00")
	_ = binary.Write(&b, le, []uint32{uint32(len(section)), rva, uint32(len(section)), headers, 0, 0, 0, 0x40000040})
	b.Write(make([]byte, headers-b.Len()))
	b.Write(section)
	return b.Bytes()
}

// versionInfo returns a VS_VERSIONINFO resource with strs.
func versionInfo(strs []string) []byte {
	var table []byte
	for i := 0; i < len(strs); i += 2 {
		table = append(pad(table), node(strs[i], len(strs[i+1])+1, utf16z(strs[i+1]))...)
	}
	info := node("StringFileInfo", 0, node("040904b0", 0, table))
	vars := node("VarFileInfo", 0, node("Translation", 4, []byte{9, 4, 0xb0, 4}))
	fixed := make([]byte, 52)
	binary.LittleEndian.PutUint32(fixed, 0xFEEF04BD)
	return node("VS_VERSION_INFO", len(fixed), append(append(fixed, vars...), info...))
}

// node returns a node of the resource, whose content is its value or its
// children.
func node(name string, valueLen int, content []byte) []byte {
	b := append(make([]byte, 6), utf16z(name)...)
	b = append(pad(b), content...)
	binary.LittleEndian.PutUint16(b, uint16(len(b)))
	binary.LittleEndian.PutUint16(b[2:], uint16(valueLen))
	return pad(b)
}

func pad(b []byte) []byte {
	for len(b)%4 != 0 {
		b = append(b, 0)
	}
	return b
}

func utf16z(s string) []byte {
	var b []byte
	for _, u := range utf16.Encode([]rune(s + "\x00")) {
		b = binary.LittleEndian.AppendUint16(b, u)
	}
	return b
}

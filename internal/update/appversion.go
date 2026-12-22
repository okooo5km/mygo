package update

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

// The signature of an archive covers its bytes, not the version its manifest
// gives it, and nothing signs the manifest: whoever can write the feed could
// offer an archive of an earlier version, which the app's key signed when it
// was new, as version 99.0.0. So the updater reads the version of the app it
// unpacked, which the signature does cover, before it installs it.

// CheckPackage returns an error unless the app unpacked in dir, for goos, is of
// version want, which its manifest says, and newer than current, the running
// one's. exe is the file name of the running executable, whose namesake in dir
// has the version on Windows.
//
// A package whose version cannot be read is refused. `mygo build` writes the
// version into every bundle and every Windows executable, where
// Application.Version reads it, so an app without one could not look for
// updates either; and letting it pass would leave the check to be passed by
// any archive that has none. On other systems nothing but the executable's own
// code knows its version, and nothing is checked.
func CheckPackage(dir, goos, exe, want, current string) error {
	var got string
	var err error
	switch goos {
	case "darwin":
		got, err = bundleVersion(dir)
	case "windows":
		got, err = windowsAppVersion(dir, exe)
	default:
		return nil
	}
	if err != nil {
		return fmt.Errorf("cannot read the version of the app in the update: %w", err)
	}
	if comparePadded(got, want) != 0 {
		return fmt.Errorf("the update holds version %s of the app, not %s", got, want)
	}
	if comparePadded(got, current) <= 0 {
		return fmt.Errorf("the update holds version %s of the app, which is not newer than %s", got, current)
	}
	return nil
}

// comparePadded compares versions as Compare does, with the numbers that one
// lacks as zeros: Windows gives 1.2.3 as 1.2.3.0.
func comparePadded(a, b string) int { return Compare(padVersion(a), padVersion(b)) }

func padVersion(v string) string {
	v, _, _ = strings.Cut(strings.TrimSpace(v), "+")
	release, pre, isPre := strings.Cut(v, "-")
	for strings.Count(release, ".") < 3 {
		release += ".0"
	}
	if isPre {
		release += "-" + pre
	}
	return release
}

// bundleVersion returns the CFBundleShortVersionString of the app bundle that
// dir holds.
func bundleVersion(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	if len(entries) != 1 || !strings.HasSuffix(entries[0].Name(), ".app") {
		return "", errors.New("the update holds no app bundle")
	}
	b, err := os.ReadFile(filepath.Join(dir, entries[0].Name(), "Contents", "Info.plist"))
	if err != nil {
		return "", err
	}
	v, err := plistString(b, "CFBundleShortVersionString")
	if err == nil && v == "" {
		err = errors.New("Info.plist has no CFBundleShortVersionString")
	}
	return v, err
}

// plistString returns the string of key in the dictionary of an XML property
// list, not in one nested in it, or "" without one.
func plistString(plist []byte, key string) (string, error) {
	d := xml.NewDecoder(bytes.NewReader(plist))
	depth, last := 0, ""
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			// plist, dict, then the keys and values of the app's own.
			if depth++; depth != 3 {
				continue
			}
			if t.Name.Local != "key" && t.Name.Local != "string" {
				last = ""
				continue
			}
			var text string
			if err := d.DecodeElement(&text, &t); err != nil {
				return "", err
			}
			depth-- // DecodeElement read the end of the element
			if t.Name.Local == "key" {
				last = text
			} else if last == key {
				return strings.TrimSpace(text), nil
			}
		case xml.EndElement:
			depth--
		}
	}
}

// windowsAppVersion returns the version of the app in dir: of its executable
// exe, or, when it has none by that name, as where the user renamed the running
// one, of the executable that `mygo build` made.
func windowsAppVersion(dir, exe string) (string, error) {
	v, _, err := exeVersion(filepath.Join(dir, exe))
	if err == nil {
		return v, nil
	}
	entries, rerr := os.ReadDir(dir)
	if rerr != nil {
		return "", rerr
	}
	for _, e := range entries {
		if !strings.EqualFold(filepath.Ext(e.Name()), ".exe") || !e.Type().IsRegular() {
			continue
		}
		if v, identifier, err := exeVersion(filepath.Join(dir, e.Name())); err == nil && identifier != "" {
			return v, nil
		}
	}
	return "", err
}

// exeVersion returns the ProductVersion that the version resource of the
// Windows executable at path holds, which Application.Version returns, and its
// MyGoIdentifier. It is ProductVersion, not the numbers beside it, for these
// have no prerelease: those of 1.3.0-beta.1 are 1.3.0.0.
func exeVersion(path string) (version, identifier string, err error) {
	f, err := pe.Open(path)
	if err != nil {
		return "", "", err
	}
	defer f.Close()
	var dirs []pe.DataDirectory
	switch h := f.OptionalHeader.(type) {
	case *pe.OptionalHeader64:
		dirs = h.DataDirectory[:]
	case *pe.OptionalHeader32:
		dirs = h.DataDirectory[:]
	default:
		return "", "", errors.New("not a Windows executable")
	}
	at := dirs[pe.IMAGE_DIRECTORY_ENTRY_RESOURCE].VirtualAddress
	for _, s := range f.Sections {
		if at == 0 || at < s.VirtualAddress || at-s.VirtualAddress >= s.Size {
			continue
		}
		data, err := s.Data()
		if err != nil {
			return "", "", err
		}
		res, err := versionResource(data, at-s.VirtualAddress, s.VirtualAddress)
		if err != nil {
			return "", "", err
		}
		strs := map[string]string{}
		versionStrings(res, 0, strs)
		if strs["ProductVersion"] == "" {
			return "", "", errors.New("the version resource has no ProductVersion")
		}
		return strs["ProductVersion"], strs["MyGoIdentifier"], nil
	}
	return "", "", errors.New("the executable has no resources")
}

// versionResource returns the first resource of type RT_VERSION in section, a
// section loaded at the address base whose resource directory is at root.
func versionResource(section []byte, root, base uint32) ([]byte, error) {
	const rtVersion = 16
	le := binary.LittleEndian
	bad := errors.New("the resources of the executable are damaged")
	at := root
	// Three levels: the type, the name and the language, whose entry is the
	// data's. Entries with names, not numbers, come first.
	for level := range 3 {
		if uint64(at)+16 > uint64(len(section)) {
			return nil, bad
		}
		n := uint32(le.Uint16(section[at+12:])) + uint32(le.Uint16(section[at+14:]))
		if uint64(at)+16+8*uint64(n) > uint64(len(section)) {
			return nil, bad
		}
		found := false
		var next uint32
		for i := range n {
			entry := section[at+16+8*i:]
			if level > 0 || le.Uint32(entry) == rtVersion {
				next, found = le.Uint32(entry[4:]), true
				break
			}
		}
		if !found {
			return nil, errors.New("the executable has no version resource")
		}
		if isDir := next&(1<<31) != 0; isDir != (level < 2) {
			return nil, bad
		}
		at = root + next&^(1<<31)
	}
	if uint64(at)+16 > uint64(len(section)) {
		return nil, bad
	}
	offset, size := uint64(le.Uint32(section[at:])), uint64(le.Uint32(section[at+4:]))
	if offset < uint64(base) || offset-uint64(base)+size > uint64(len(section)) {
		return nil, bad
	}
	return section[offset-uint64(base):][:size], nil
}

// versionStrings adds the strings of b, nodes of a VS_VERSIONINFO resource of
// that depth, to strs: the first of each name, which is the app's own
// language's. A node is its length, the length of its value, its type, its
// name in UTF-16, the value and its children, each aligned on 32 bits; the
// strings are the fourth level: VS_VERSION_INFO, StringFileInfo, a language,
// the string.
func versionStrings(b []byte, depth int, strs map[string]string) {
	le := binary.LittleEndian
	align := func(n int) int { return (n + 3) &^ 3 }
	for len(b) >= 6 {
		size, valueLen := int(le.Uint16(b)), int(le.Uint16(b[2:]))
		if size < 6 || size > len(b) {
			return
		}
		node := b[:size]
		name, n := utf16z(node[6:])
		at := min(align(6+n), size)
		switch {
		case depth == 3:
			if _, ok := strs[name]; !ok {
				strs[name], _ = utf16z(node[at:])
			}
		case depth != 1 || name == "StringFileInfo":
			// Only the root has a value, the numbers of the version.
			versionStrings(node[min(align(at+valueLen), size):], depth+1, strs)
		}
		b = b[min(align(size), len(b)):]
	}
}

// utf16z returns the text of b up to a NUL, and the bytes it takes with it.
func utf16z(b []byte) (string, int) {
	var u []uint16
	for i := 0; i+1 < len(b); i += 2 {
		c := binary.LittleEndian.Uint16(b[i:])
		if c == 0 {
			return string(utf16.Decode(u)), i + 2
		}
		u = append(u, c)
	}
	return string(utf16.Decode(u)), len(b)
}

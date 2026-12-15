package main

import (
	"bytes"
	"os"
	"strconv"
)

// appVersion goes up by one every time a new Sincronizador.exe is published.
// The marker below is stored inside the .exe so a running copy can tell
// whether the copy in the project folder is newer.
const versionMarker = "@@SINC-VER:3@@"

// appVersion is the number inside versionMarker.
var appVersion = func() int {
	v, _ := strconv.Atoi(versionMarker[len("@@SINC-VER:") : len(versionMarker)-2])
	return v
}()

// markerPrefix is built backwards at run time so the search text itself is
// not stored in the program next to the real marker.
func markerPrefix() []byte {
	r := []byte(":REV-CNIS@@")
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return r
}

// fileVersion reads the version stored inside another Sincronizador.exe.
// Copies older than version 2 have no marker and count as version 1.
func fileVersion(path string) int {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	p := markerPrefix()
	i := bytes.Index(b, p)
	if i < 0 {
		return 1
	}
	rest := b[i+len(p):]
	end := bytes.Index(rest, []byte("@@"))
	if end < 0 || end > 6 {
		return 1
	}
	v, err := strconv.Atoi(string(rest[:end]))
	if err != nil {
		return 1
	}
	return v
}

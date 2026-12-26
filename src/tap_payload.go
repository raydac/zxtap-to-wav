package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path"
	"strings"
)

const maxTapPayloadBytes = 16 << 20

func ExtractTapPayload(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("TAP data is empty")
	}
	if !isZipArchive(data) {
		return data, nil
	}
	return extractTapFromZip(data)
}

func isZipArchive(data []byte) bool {
	if len(data) < 4 {
		return false
	}
	return data[0] == 'P' && data[1] == 'K' &&
		((data[2] == 3 && data[3] == 4) ||
			(data[2] == 5 && data[3] == 6) ||
			(data[2] == 7 && data[3] == 8))
}

func extractTapFromZip(data []byte) ([]byte, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("cannot read ZIP archive: %w", err)
	}

	var tapFiles []*zip.File
	var regularFiles []*zip.File
	for _, file := range reader.File {
		if file.FileInfo().IsDir() || isIgnorableZipEntry(file.Name) {
			continue
		}
		regularFiles = append(regularFiles, file)
		if strings.HasSuffix(strings.ToLower(path.Base(file.Name)), ".tap") {
			tapFiles = append(tapFiles, file)
		}
	}

	switch {
	case len(tapFiles) == 1:
		return readZipFile(tapFiles[0])
	case len(tapFiles) > 1:
		return nil, fmt.Errorf("ZIP archive contains %d TAP files, expected one", len(tapFiles))
	case len(regularFiles) == 1:
		return readZipFile(regularFiles[0])
	default:
		return nil, fmt.Errorf("ZIP archive does not contain a TAP file")
	}
}

func isIgnorableZipEntry(name string) bool {
	normalized := strings.ReplaceAll(name, "\\", "/")
	base := path.Base(normalized)
	return strings.HasPrefix(normalized, "__MACOSX/") ||
		strings.HasPrefix(base, ".") ||
		strings.HasPrefix(base, "._")
}

func readZipFile(file *zip.File) ([]byte, error) {
	if file.UncompressedSize64 > maxTapPayloadBytes {
		return nil, fmt.Errorf("TAP payload in ZIP is too large: %d bytes", file.UncompressedSize64)
	}

	reader, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("cannot open %s in ZIP archive: %w", file.Name, err)
	}
	defer reader.Close()

	payload, err := io.ReadAll(io.LimitReader(reader, maxTapPayloadBytes+1))
	if err != nil {
		return nil, fmt.Errorf("cannot read %s from ZIP archive: %w", file.Name, err)
	}
	if len(payload) > maxTapPayloadBytes {
		return nil, fmt.Errorf("TAP payload in ZIP is too large")
	}
	if len(payload) == 0 {
		return nil, fmt.Errorf("TAP file %s in ZIP archive is empty", file.Name)
	}
	return payload, nil
}

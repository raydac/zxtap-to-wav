package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const gauntletBlockCount = 134

func validTestTap() []byte {
	return []byte{7, 0, 1, 2, 3, 4, 5, 6, 7, 4, 0, 3, 5, 6, 0}
}

func TestParseTap(t *testing.T) {
	blocks, err := ParseTap(bytes.NewReader(validTestTap()), nil)
	if err != nil {
		t.Error("Unexpected error", err)
	}

	if len(blocks) != 2 {
		t.Error("Unexpected number of blocks", len(blocks))
	}
}

func TestParseTapRejectsTruncatedData(t *testing.T) {
	_, err := ParseTap(bytes.NewReader([]byte{7, 0, 1, 2, 3}), nil)
	if err == nil || !strings.Contains(err.Error(), "truncated TAP file") {
		t.Fatalf("expected truncated TAP error, got %v", err)
	}
}

func TestParseTapRejectsLeftoverByte(t *testing.T) {
	_, err := ParseTap(bytes.NewReader(append(validTestTap(), 0x01)), nil)
	if err == nil || !strings.Contains(err.Error(), "truncated TAP file") {
		t.Fatalf("expected truncated TAP error, got %v", err)
	}
}

func TestParseTapRejectsBadChecksum(t *testing.T) {
	_, err := ParseTap(bytes.NewReader([]byte{7, 0, 1, 2, 3, 4, 5, 6, 99}), nil)
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected checksum mismatch, got %v", err)
	}
}

func TestParseGauntletTap(t *testing.T) {
	blocks, err := ParseTap(bytes.NewReader(readTestdata(t, "GAUNTDDN.TAP")), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != gauntletBlockCount {
		t.Fatalf("unexpected Gauntlet block count: %d", len(blocks))
	}
}

func TestExtractTapPayloadKeepsRawTap(t *testing.T) {
	raw := validTestTap()
	payload, err := ExtractTapPayload(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(payload, raw) {
		t.Fatalf("raw TAP payload changed: %v", payload)
	}
}

func TestExtractTapPayloadRejectsEmptyData(t *testing.T) {
	if _, err := ExtractTapPayload(nil); err == nil {
		t.Fatal("expected error for empty TAP data")
	}
}

func TestExtractTapPayloadFromTapZip(t *testing.T) {
	raw := validTestTap()
	archive := mustZip(t, map[string][]byte{
		"game.tap":            raw,
		"SCRSHOT/GAME.SCR":    []byte("screenshot"),
		"__MACOSX/._game.tap": []byte("appledouble"),
	})

	payload, err := ExtractTapPayload(archive)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(payload, raw) {
		t.Fatalf("extracted TAP does not match original")
	}

	blocks, err := ParseTap(bytes.NewReader(payload), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 2 {
		t.Fatalf("unexpected number of blocks: %d", len(blocks))
	}
}

func TestExtractGauntletTapZipMatchesRawTap(t *testing.T) {
	raw := readTestdata(t, "GAUNTDDN.TAP")
	payload, err := ExtractTapPayload(readTestdata(t, "Gauntlet-TheDeeperDungeons.tap.zip"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(payload, raw) {
		t.Fatal("Gauntlet ZIP payload does not match GAUNTDDN.TAP")
	}

	blocks, err := ParseTap(bytes.NewReader(payload), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != gauntletBlockCount {
		t.Fatalf("unexpected Gauntlet ZIP block count: %d", len(blocks))
	}
}

func TestExtractTapPayloadFromNestedTapWithSpace(t *testing.T) {
	raw := validTestTap()
	archive := mustZip(t, map[string][]byte{
		"GAMES/Moley Christmas.tap": raw,
		"GAMES/readme.txt":          []byte("info"),
	})

	payload, err := ExtractTapPayload(archive)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(payload, raw) {
		t.Fatal("nested TAP with space was not extracted")
	}
}

func TestExtractTapPayloadUsesSingleFileWithoutTapExtension(t *testing.T) {
	raw := validTestTap()
	archive := mustZip(t, map[string][]byte{
		"game.bin": raw,
	})

	payload, err := ExtractTapPayload(archive)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(payload, raw) {
		t.Fatal("single ZIP member was not used as TAP payload")
	}
}

func TestExtractTapPayloadRejectsSeveralTapFiles(t *testing.T) {
	archive := mustZip(t, map[string][]byte{
		"side-a.tap": validTestTap(),
		"side-b.tap": validTestTap(),
	})

	if _, err := ExtractTapPayload(archive); err == nil || !strings.Contains(err.Error(), "2 TAP files") {
		t.Fatalf("expected multiple TAP error, got %v", err)
	}
}

func TestExtractTapPayloadRejectsZipWithoutTap(t *testing.T) {
	archive := mustZip(t, map[string][]byte{
		"readme.txt": []byte("no tape here"),
		"cover.scr":  []byte("screen"),
	})

	if _, err := ExtractTapPayload(archive); err == nil {
		t.Fatal("expected error for ZIP without TAP file")
	}
}

func TestExtractTapPayloadRejectsCorruptZip(t *testing.T) {
	if _, err := ExtractTapPayload([]byte{'P', 'K', 3, 4, 'b', 'a', 'd'}); err == nil {
		t.Fatal("expected error for corrupt ZIP archive")
	}
}

func TestPrepareWavFromValidTap(t *testing.T) {
	blocks, err := ParseTap(bytes.NewReader(validTestTap()), nil)
	if err != nil {
		t.Fatal(err)
	}

	wavData, err := PrepareWav(blocks, false, 0, false, 22050, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(wavData) == 0 {
		t.Fatal("expected generated sound data")
	}
}

func TestPrepareWavRejectsLowFrequency(t *testing.T) {
	blocks, err := ParseTap(bytes.NewReader(validTestTap()), nil)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := PrepareWav(blocks, false, 0, false, 8000, nil); err == nil {
		t.Fatal("expected error for low WAV frequency")
	}
}

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func mustZip(t *testing.T, files map[string][]byte) []byte {
	t.Helper()

	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, content := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

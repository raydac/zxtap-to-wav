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

func tapBlock(data ...byte) []byte {
	var checksum byte
	for _, value := range data {
		checksum ^= value
	}
	length := len(data) + 1
	block := []byte{byte(length), byte(length >> 8)}
	block = append(block, data...)
	return append(block, checksum)
}

func singleTapPayload(t *testing.T, data []byte) []byte {
	t.Helper()

	payloads, err := ExtractTapPayloads(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(payloads) != 1 {
		t.Fatalf("expected one TAP payload, got %d", len(payloads))
	}
	return payloads[0].Data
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

func TestExtractTapPayloadsKeepsRawTap(t *testing.T) {
	raw := validTestTap()
	payloads, err := ExtractTapPayloads(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(payloads) != 1 || !bytes.Equal(payloads[0].Data, raw) {
		t.Fatalf("raw TAP payload changed: %+v", payloads)
	}
}

func TestExtractTapPayloadsRejectsEmptyData(t *testing.T) {
	if _, err := ExtractTapPayloads(nil); err == nil {
		t.Fatal("expected error for empty TAP data")
	}
}

func TestExtractTapPayloadsFromTapZip(t *testing.T) {
	raw := validTestTap()
	archive := mustZip(t, map[string][]byte{
		"game.tap":            raw,
		"SCRSHOT/GAME.SCR":    []byte("screenshot"),
		"__MACOSX/._game.tap": []byte("appledouble"),
	})

	payload := singleTapPayload(t, archive)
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
	payload := singleTapPayload(t, readTestdata(t, "Gauntlet-TheDeeperDungeons.tap.zip"))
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

func TestExtractTapPayloadsFromNestedTapWithSpace(t *testing.T) {
	raw := validTestTap()
	archive := mustZip(t, map[string][]byte{
		"GAMES/Moley Christmas.tap": raw,
		"GAMES/readme.txt":          []byte("info"),
	})

	payload := singleTapPayload(t, archive)
	if !bytes.Equal(payload, raw) {
		t.Fatal("nested TAP with space was not extracted")
	}
}

func TestExtractTapPayloadsUsesSingleFileWithoutTapExtension(t *testing.T) {
	raw := validTestTap()
	archive := mustZip(t, map[string][]byte{
		"game.bin": raw,
	})

	payload := singleTapPayload(t, archive)
	if !bytes.Equal(payload, raw) {
		t.Fatal("single ZIP member was not used as TAP payload")
	}
}

func TestExtractTapPayloadsSortsSeveralTapFilesByName(t *testing.T) {
	alpha := tapBlock(0xFF, 1, 2, 3)
	zeta := tapBlock(0xFF, 9, 8, 7)
	archive := mustZip(t, map[string][]byte{
		"zeta.tap":   zeta,
		"Alpha.tap":  alpha,
		"readme.txt": []byte("ignore me"),
	})

	payloads, err := ExtractTapPayloads(archive)
	if err != nil {
		t.Fatal(err)
	}
	if len(payloads) != 2 {
		t.Fatalf("expected 2 TAP payloads, got %d", len(payloads))
	}
	if payloads[0].Name != "Alpha.tap" || payloads[1].Name != "zeta.tap" {
		t.Fatalf("unexpected TAP order: %s, %s", payloads[0].Name, payloads[1].Name)
	}
	if !bytes.Equal(payloads[0].Data, alpha) || !bytes.Equal(payloads[1].Data, zeta) {
		t.Fatal("sorted TAP payloads do not match archive members")
	}
}

func TestParseTapPayloadsEncodesSeveralTapFilesInOrder(t *testing.T) {
	alpha := tapBlock(0xFF, 1, 2, 3)
	zeta := tapBlock(0xFF, 9, 8, 7)
	archive := mustZip(t, map[string][]byte{
		"zeta.tap":  zeta,
		"Alpha.tap": alpha,
	})

	payloads, err := ExtractTapPayloads(archive)
	if err != nil {
		t.Fatal(err)
	}

	blocks, err := ParseTapPayloads(payloads, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 2 {
		t.Fatalf("unexpected combined block count: %d", len(blocks))
	}
	if !bytes.Equal(*blocks[0].Data, []byte{0xFF, 1, 2, 3}) {
		t.Fatalf("first encoded TAP is not Alpha.tap: %v", *blocks[0].Data)
	}
	if !bytes.Equal(*blocks[1].Data, []byte{0xFF, 9, 8, 7}) {
		t.Fatalf("second encoded TAP is not zeta.tap: %v", *blocks[1].Data)
	}

	wavData, err := PrepareWav(blocks, false, 0, false, 22050, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(wavData) == 0 {
		t.Fatal("expected generated sound data from several TAP files")
	}
}

func TestExtractTapPayloadsRejectsZipWithoutTap(t *testing.T) {
	archive := mustZip(t, map[string][]byte{
		"readme.txt": []byte("no tape here"),
		"cover.scr":  []byte("screen"),
	})

	if _, err := ExtractTapPayloads(archive); err == nil {
		t.Fatal("expected error for ZIP without TAP file")
	}
}

func TestExtractTapPayloadsRejectsCorruptZip(t *testing.T) {
	if _, err := ExtractTapPayloads([]byte{'P', 'K', 3, 4, 'b', 'a', 'd'}); err == nil {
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

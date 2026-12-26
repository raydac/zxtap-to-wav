package zxtape

import (
	"bytes"
	"strings"
	"testing"
)

func TestReadTapeBlock(t *testing.T) {
	block, err := ReadTapeBlock(bytes.NewReader([]byte{7, 0, 1, 2, 3, 4, 5, 6, 7}))
	if err != nil {
		t.Fatal("Unexpected IO error", err)
	}
	if block == nil {
		t.Fatal("Block is nil")
	}
	if len(*block.Data) != 6 {
		t.Error("Wrong data length", len(*block.Data))
	}
	if block.Checksum != 7 {
		t.Error("Wrong checksum value", block.Checksum)
	}
}

func TestReadTapeBlockRejectsBadChecksum(t *testing.T) {
	_, err := ReadTapeBlock(bytes.NewReader([]byte{7, 0, 1, 2, 3, 4, 5, 6, 99}))
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected checksum mismatch, got %v", err)
	}
}

func TestReadTapeBlockRejectsTruncatedData(t *testing.T) {
	_, err := ReadTapeBlock(bytes.NewReader([]byte{7, 0, 1, 2}))
	if err == nil || !strings.Contains(err.Error(), "truncated TAP file") {
		t.Fatalf("expected truncated TAP error, got %v", err)
	}
}

func TestReadTapeBlockRejectsTooShortBlock(t *testing.T) {
	_, err := ReadTapeBlock(bytes.NewReader([]byte{1, 0, 0x55}))
	if err == nil || !strings.Contains(err.Error(), "wrong tape block length") {
		t.Fatalf("expected wrong length error, got %v", err)
	}
}

func TestToStringUsesHeaderType(t *testing.T) {
	data := []byte{0, 9, 'T', 'E', 'S', 'T', ' ', ' ', ' ', ' ', ' ', ' ', 0, 0, 0, 0, 0, 0}
	block := TapeBlock{Data: &data, Checksum: 0}

	text := block.ToString()
	if text != `"TEST      ", HEADER,  9, 18 byte(s)` {
		t.Fatalf("unexpected header description: %s", text)
	}
}

func TestToStringDoesNotTreatDataByteAsType(t *testing.T) {
	data := make([]byte, 18)
	data[0] = 255
	data[1] = 3
	block := TapeBlock{Data: &data, Checksum: 0}

	text := block.ToString()
	if text != `"..........",  DATA ,  ------, 18 byte(s)` {
		t.Fatalf("unexpected data description: %s", text)
	}
}

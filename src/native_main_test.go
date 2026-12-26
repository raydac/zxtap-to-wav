//go:build !(js && wasm)

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestExtractNameFromTapZip(t *testing.T) {
	if got := extractName("/tmp/JetSetWillyII.tap.zip"); got != "JetSetWillyII" {
		t.Fatalf("unexpected extracted name: %s", got)
	}
	if got := extractName("RENEGADE.TAP.ZIP"); got != "RENEGADE" {
		t.Fatalf("unexpected extracted name: %s", got)
	}
	if got := extractName("RENEGADE.tap"); got != "RENEGADE" {
		t.Fatalf("unexpected extracted name: %s", got)
	}
	if got := extractName(`C:\games\JetSetWillyII.tap.zip`); got != "JetSetWillyII" {
		t.Fatalf("unexpected extracted Windows name: %s", got)
	}
	if got := extractName(`C:\games\RENEGADE.tap`); got != "RENEGADE" {
		t.Fatalf("unexpected extracted Windows name: %s", got)
	}
	if got := extractName("Gauntlet-TheDeeperDungeons.tap.zip"); got != "Gauntlet-TheDeeperDungeons" {
		t.Fatalf("unexpected extracted Gauntlet name: %s", got)
	}
}

func TestLoadGauntletTapAndZip(t *testing.T) {
	tapBlocks, err := loadTapFile("testdata/GAUNTDDN.TAP", nil)
	if err != nil {
		t.Fatal(err)
	}
	zipBlocks, err := loadTapFile("testdata/Gauntlet-TheDeeperDungeons.tap.zip", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tapBlocks) != gauntletBlockCount || len(zipBlocks) != gauntletBlockCount {
		t.Fatalf("unexpected block counts: tap=%d zip=%d", len(tapBlocks), len(zipBlocks))
	}
	if !bytes.Equal(*tapBlocks[0].Data, *zipBlocks[0].Data) {
		t.Fatal("Gauntlet TAP and ZIP first blocks differ")
	}
}

func TestLoadSeveralTapFilesFromZip(t *testing.T) {
	archive := mustZip(t, map[string][]byte{
		"zeta.tap":  tapBlock(0xFF, 9, 8, 7),
		"Alpha.tap": tapBlock(0xFF, 1, 2, 3),
	})

	zipPath := filepath.Join(t.TempDir(), "multi.tap.zip")
	if err := os.WriteFile(zipPath, archive, 0o644); err != nil {
		t.Fatal(err)
	}

	blocks, err := loadTapFile(zipPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 2 {
		t.Fatalf("unexpected combined block count: %d", len(blocks))
	}
	if !bytes.Equal(*blocks[0].Data, []byte{0xFF, 1, 2, 3}) {
		t.Fatalf("CLI load did not start with Alpha.tap: %v", *blocks[0].Data)
	}
}

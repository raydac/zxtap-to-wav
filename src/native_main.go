//go:build !(js && wasm)

package main

import (
	"bytes"
	"flag"
	"fmt"
	wav "github.com/raydac/zxtap-wav"
	zxtape "github.com/raydac/zxtap-zxtape"
	"log"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

var fileInName string
var fileOutName string
var amplify bool
var gapBetweenFiles int
var silenceOnStart bool
var freq int

func init() {
	flag.StringVar(&fileInName, "i", "", "source TAP or TAP.ZIP file")
	flag.StringVar(&fileOutName, "o", "", "target WAV file")
	flag.BoolVar(&amplify, "a", false, "amplify sound signal")
	flag.BoolVar(&silenceOnStart, "s", false, "add silence before the first file")
	flag.IntVar(&gapBetweenFiles, "g", 1, "time gap between sound blocks, in seconds")
	flag.IntVar(&freq, "f", 22050, "frequency of result wav, in Hz")
	flag.Usage = func() {
		fmt.Fprintf(os.Stdout, "Usage of %s:\n", filepath.Base(os.Args[0]))
		flag.PrintDefaults()
	}
}

func header() {
	fmt.Printf(`
  TAP2WAV converter of .TAP files (a format for ZX-Spectrum emulators) into its .WAV image (PCM, mono).
  Project page : %s
        Author : %s
       Version : %s

`, __PROJECTURI__, __AUTHOR__, __VERSION__)
}

func loadTapFile(filePath string, consumer *func(string)) ([]*zxtape.TapeBlock, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	tapData, err := ExtractTapPayload(data)
	if err != nil {
		return nil, err
	}

	blocks, err := ParseTap(bytes.NewReader(tapData), consumer)
	if err != nil {
		return nil, err
	}
	if len(blocks) == 0 {
		return nil, fmt.Errorf("TAP file contains no data blocks")
	}
	return blocks, nil
}

func saveWav(tape []*zxtape.TapeBlock, filePath string, freq int, consumer *func(string)) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}

	var data, errPrepare = PrepareWav(tape, amplify, gapBetweenFiles, silenceOnStart, freq, consumer)
	if errPrepare != nil {
		file.Close()
		return errPrepare
	}

	if err := wav.WriteWav(file, freq, &data); err != nil {
		file.Close()
		return err
	}

	return file.Close()
}

func extractName(filename string) string {
	basename := fileBaseName(filename)
	lowerName := strings.ToLower(basename)
	if strings.HasSuffix(lowerName, ".tap.zip") {
		return basename[:len(basename)-len(".tap.zip")]
	}
	return strings.TrimSuffix(basename, filepath.Ext(basename))
}

func fileBaseName(filename string) string {
	normalized := strings.ReplaceAll(filename, "\\", "/")
	return path.Base(normalized)
}

func sizeToHuman(path string) string {
	fi, err := os.Stat(path)
	if err != nil {
		return "<unknown>"
	}

	length := fi.Size()

	return strconv.FormatInt(length/1024, 10) + " Kb"
}

func main() {
	header()

	consoleOutputLn := func(s string) {
		fmt.Println(s)
	}

	consoleOutput := func(s string) {
		fmt.Print(s)
	}

	flag.Parse()

	if freq < 11025 {
		log.Fatal("Unexpected WAV frequency, must be >= 11025 Hz")
	}

	if gapBetweenFiles < 0 {
		log.Fatal("Unexpected gap between files, must be >= 0 seconds")
	}

	if len(fileInName) == 0 {
		flag.PrintDefaults()
		os.Exit(1)
	}

	if len(fileOutName) == 0 {
		fileOutName = filepath.Dir(fileInName) + string(os.PathSeparator) + extractName(fileInName) + ".wav"
	}

	parsedTape, err := loadTapFile(fileInName, &consoleOutputLn)
	if err != nil {
		log.Fatal(err)
	}

	err = saveWav(parsedTape, fileOutName, freq, &consoleOutput)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("The Result WAV file size is %s\n", sizeToHuman(fileOutName))
}

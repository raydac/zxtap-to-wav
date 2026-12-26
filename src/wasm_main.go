//go:build js || wasm

package main

import (
	"bytes"
	"fmt"
	wav "github.com/raydac/zxtap-wav"
	"math"
	"strconv"
	"syscall/js"
)

func ProcessTapArray(this js.Value, args []js.Value) (result interface{}) {
	defer func() {
		if recovered := recover(); recovered != nil {
			result = wasmResult(nil, fmt.Sprintf("invalid conversion input: %v", recovered))
		}
	}()

	if len(args) < 5 {
		return wasmResult(nil, "missing arguments")
	}

	data, err := readTapBytes(args[0])
	if err != nil {
		return wasmResult(nil, err.Error())
	}

	consoleOutput := func(s string) {
		js.Global().Get("console").Call("log", s)
	}

	consoleOutput("Received " + strconv.Itoa(len(data)) + " bytes")

	amplify, err := readBoolArg(args[1], "amplify")
	if err != nil {
		return wasmResult(nil, err.Error())
	}
	gapBetweenFiles, err := readIntArg(args[2], "gap between files")
	if err != nil {
		return wasmResult(nil, err.Error())
	}
	if gapBetweenFiles < 0 {
		return wasmResult(nil, "gap between files must be non-negative")
	}
	silenceOnStart, err := readBoolArg(args[3], "silence on start")
	if err != nil {
		return wasmResult(nil, err.Error())
	}
	freq, err := readIntArg(args[4], "frequency")
	if err != nil {
		return wasmResult(nil, err.Error())
	}
	if freq < 11025 {
		return wasmResult(nil, "frequency must be >= 11025 Hz")
	}

	tapData, err := ExtractTapPayload(data)
	if err != nil {
		return wasmResult(nil, "error during extract tap data: "+err.Error())
	}

	parsedTape, err := ParseTap(BytesToReader(tapData), &consoleOutput)
	if err != nil {
		return wasmResult(nil, "error during parse tap data: "+err.Error())
	}
	if len(parsedTape) == 0 {
		return wasmResult(nil, "TAP file contains no data blocks")
	}
	consoleOutput("Tap parsed to " + strconv.Itoa(len(parsedTape)) + " part(s)")
	consoleOutput("Making WAV " + strconv.Itoa(freq) + "Hz")

	wavData, errPrepare := PrepareWav(parsedTape, amplify, gapBetweenFiles, silenceOnStart, freq, &consoleOutput)
	if errPrepare != nil {
		return wasmResult(nil, "error during prepare wav: "+errPrepare.Error())
	}

	var buf bytes.Buffer
	if err := wav.WriteWav(&buf, freq, &wavData); err != nil {
		return wasmResult(nil, "error during form wav data: "+err.Error())
	}
	resultWavData := buf.Bytes()

	consoleOutput("Generated WAV data " + strconv.Itoa(len(resultWavData)) + " bytes")

	uint8Array := js.Global().Get("Uint8Array").New(len(resultWavData))
	js.CopyBytesToJS(uint8Array, resultWavData)

	consoleOutput("Converted into Uint8Array " + strconv.Itoa(uint8Array.Get("length").Int()) + " bytes")

	return wasmResult(uint8Array, nil)
}

func wasmResult(data interface{}, err interface{}) interface{} {
	return js.ValueOf(map[string]interface{}{
		"data":  data,
		"error": err,
	})
}

func readTapBytes(src js.Value) ([]byte, error) {
	if src.Type() != js.TypeObject || src.IsNull() || src.IsUndefined() {
		return nil, fmt.Errorf("first argument must be Uint8Array")
	}
	if src.Get("byteLength").Type() != js.TypeNumber || src.Get("length").Type() != js.TypeNumber {
		return nil, fmt.Errorf("first argument must be Uint8Array")
	}

	length := src.Get("byteLength").Int()
	if length < 0 {
		return nil, fmt.Errorf("TAP data length is invalid")
	}

	data := make([]byte, length)
	js.CopyBytesToGo(data, src)
	return data, nil
}

func readBoolArg(value js.Value, name string) (bool, error) {
	if value.Type() != js.TypeBoolean {
		return false, fmt.Errorf("%s must be a boolean", name)
	}
	return value.Bool(), nil
}

func readIntArg(value js.Value, name string) (int, error) {
	if value.Type() != js.TypeNumber {
		return 0, fmt.Errorf("%s must be a number", name)
	}

	number := value.Float()
	if math.IsNaN(number) || math.IsInf(number, 0) {
		return 0, fmt.Errorf("%s must be a finite number", name)
	}
	if number != math.Trunc(number) {
		return 0, fmt.Errorf("%s must be an integer", name)
	}
	return int(number), nil
}

func main() {
	js.Global().Set("ProcessTapArray", js.FuncOf(ProcessTapArray))
	println("WASM Go runtime started")
	select {}
}

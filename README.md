[![License Apache 2.0](https://img.shields.io/badge/license-Apache%20License%202.0-green.svg)](http://www.apache.org/licenses/LICENSE-2.0)   
[![Arthur's acres sanctuary donation](arthur_sanctuary_banner.png)](https://www.arthursacresanimalsanctuary.org/donate)

A simple command-line utility that converts [.TAP](http://fileformats.archiveteam.org/wiki/TAP_(ZX_Spectrum)) files, a data format used by ZX Spectrum emulators, into [WAV](https://en.wikipedia.org/wiki/WAV) sound files. TAP files packed as `.tap.zip` archives are also supported and decoded in memory. If a ZIP contains several TAP files, they are taken in alphabetical order and encoded one by one into a single WAV file.

For a similar tool that converts binary files into WAV format for the BK-0010 personal computer, check out [bkbin2wav](https://github.com/raydac/bkbin2wav).

# Online version of the converter

There is an [online WASM-based version of the converter](https://www.igormaznitsa.com/tap2wav/index.html) that you can freely use in any browser that supports JavaScript and WASM.

# How to build?

Simply clone the project and build it using Maven with the command:
```bash
mvn clean install -Ppublish
```
The publish build also copies the latest WASM converter into the `wasm` folder as `zxtap2wav.wasm` and refreshes `wasm_exec.js` from `$(go env GOROOT)/lib/wasm/wasm_exec.js` of the Go SDK used for the build.

Alternatively, you can download [a prebuilt version from the latest release](https://github.com/raydac/zxtap-to-wav/releases/tag/1.1.0).

# Arguments
```
-a    amplify sound signal
-f int
      frequency of result wav, in Hz (default 22050)
-g int
      time gap between sound blocks, in seconds (default 1)
-i string
      source TAP or TAP.ZIP file
-o string
      target WAV file
-s    add silence before the first file
```
# Example
```
zxtap2wav -i RENEGADE.tap
zxtap2wav -i RENEGADE.tap.zip
zxtap2wav -a -i RENEGADE.tap -o RENEGADE.wav -f 44100 -s
```
# How to?

## Make longer silence interval between files in WAV
Just add `-g 2` or `-g 3` to make delay in 2 or 3 seconds.

## Add silence in start of generated WAV file
Use `-s` and silence will be generated in start of WAV file.

## I want 44100 Hz quantized WAV
Use parameter `-f 44100`

## Sound is too silent
Use flag `-a` and generated sound in WAV will be amplified to maximum.

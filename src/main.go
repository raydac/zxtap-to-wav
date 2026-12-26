package main

import (
	"bytes"
	"fmt"
	zxtape "github.com/raydac/zxtap-zxtape"
	"io"
)

const __AUTHOR__ = "Igor Maznitsa (https://www.igormaznitsa.com)"
const __VERSION__ = "1.1.1-SNAPSHOT"
const __PROJECTURI__ = "https://github.com/raydac/zxtap-to-wav"

func ParseTapPayloads(payloads []TapPayload, consumer *func(string)) ([]*zxtape.TapeBlock, error) {
	if len(payloads) == 0 {
		return nil, fmt.Errorf("TAP file contains no data blocks")
	}

	var result []*zxtape.TapeBlock
	for _, payload := range payloads {
		if payload.Name != "" && consumer != nil && *consumer != nil {
			(*consumer)(payload.Name)
		}

		blocks, err := ParseTap(BytesToReader(payload.Data), consumer)
		if err != nil {
			if payload.Name != "" {
				return nil, fmt.Errorf("%s: %w", payload.Name, err)
			}
			return nil, err
		}
		if len(blocks) == 0 {
			if payload.Name != "" {
				return nil, fmt.Errorf("TAP file %s contains no data blocks", payload.Name)
			}
			return nil, fmt.Errorf("TAP file contains no data blocks")
		}
		result = append(result, blocks...)
	}
	return result, nil
}

func ParseTap(tapReader io.Reader, consumer *func(string)) ([]*zxtape.TapeBlock, error) {
	var result []*zxtape.TapeBlock

	for {
		block, err := zxtape.ReadTapeBlock(tapReader)
		if err == nil {
			if block != nil {
				result = append(result, block)
				if consumer != nil && *consumer != nil {
					(*consumer)(block.ToString())
				}
			}
		} else {
			if err == io.EOF {
				break
			} else {
				return nil, err
			}
		}
	}

	return result, nil
}

func BytesToReader(data []byte) io.Reader {
	return bytes.NewReader(data)
}

func PrepareWav(tape []*zxtape.TapeBlock, amplify bool, gapBetweenFiles int, silenceOnStart bool, freq int, consumer *func(string)) ([]byte, error) {
	if freq < 11025 {
		return nil, fmt.Errorf("WAV frequency must be >= 11025 Hz")
	}
	if gapBetweenFiles < 0 {
		return nil, fmt.Errorf("gap between files must be non-negative")
	}

	var soundBuffer bytes.Buffer

	if consumer != nil && *consumer != nil {
		(*consumer)("Detected data blocks : ")
	}

	for index, block := range tape {
		if index > 0 || silenceOnStart {
			for i := 0; i < gapBetweenFiles; i++ {
				if consumer != nil && *consumer != nil {
					(*consumer)(".")
				}
			}
			for i := 0; i < freq*gapBetweenFiles; i++ {
				soundBuffer.WriteByte(0x80)
			}
		}

		if block == nil || block.Data == nil || len(*block.Data) == 0 {
			return nil, fmt.Errorf("tape block %d has empty data", index)
		}

		err := block.SaveSoundData(amplify, &soundBuffer, freq)
		if err != nil {
			return nil, err
		}

		var label string

		if (*block.Data)[0] < 128 {
			if len(*block.Data) == 18 {
				switch (*block.Data)[1] {
				case 0:
					label = "P"
				case 1:
					label = "N"
				case 2:
					label = "A"
				case 3:
					{
						if (*block.Data)[12] == 0x00 && (*block.Data)[13] == 0x1B && (*block.Data)[14] == 0x00 && (*block.Data)[15] == 0x40 {
							label = "$"
						} else {
							label = "C"
						}

					}
				default:
					label = "X"
				}
			} else {
				label = "u"
			}
		} else {
			label = "D"
		}

		if consumer != nil && *consumer != nil {
			(*consumer)(label)
		}
	}

	if consumer != nil && *consumer != nil {
		(*consumer)("\n")
	}

	return soundBuffer.Bytes(), nil
}

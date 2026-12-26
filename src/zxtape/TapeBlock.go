package zxtape

import (
	"bytes"
	"errors"
	"fmt"
	wav "github.com/raydac/zxtap-wav"
	zx "github.com/raydac/zxtap-zx"
	"io"
	"strconv"
)

type TapeBlock struct {
	Data     *[]byte
	Checksum byte
}

func (tb TapeBlock) ToString() string {
	if tb.Data == nil {
		return " <UNKNOWN>  , ______,  ______, 0 byte(s)"
	}

	data := *tb.Data

	if len(data) < 17 {
		return fmt.Sprintf(" <UNKNOWN>  , ______,  ______, %d byte(s)", len(data))
	}

	blockFlag := data[0]
	blockType := data[1]
	nameBytes := data[2:12]

	var result []byte
	for _, b := range nameBytes {
		if b < 0x20 || b > 0x7E {
			result = append(result, '.')
		} else {
			result = append(result, b)
		}
	}

	var flagStr string
	switch blockFlag {
	case 0:
		flagStr = "HEADER"
	case 255:
		flagStr = " DATA "
	default:
		flagStr = strconv.Itoa(int(blockFlag))
	}

	var typeStr string
	if blockFlag == 0 {
		switch blockType {
		case 0:
			typeStr = "BASIC"
		case 1:
			typeStr = "NUMERIC"
		case 2:
			typeStr = "ALPHANUMERIC"
		case 3:
			typeStr = "BYTES"
		default:
			typeStr = strconv.Itoa(int(blockType))
		}
	} else {
		typeStr = "------"
	}

	name := string(bytes.TrimRight(result, "\x00"))
	return fmt.Sprintf("\"%s\", %s,  %s, %d byte(s)", name, flagStr, typeStr, len(data))
}

func writeDataByte(data byte, hi byte, lo byte, writer *bytes.Buffer, freq int) error {
	const (
		PULSELEN_ZERO = 855
		PULSELEN_ONE  = 1710
	)

	var mask byte = 0x80
	for mask != 0 {
		pulseLen := PULSELEN_ZERO
		if (data & mask) != 0 {
			pulseLen = PULSELEN_ONE
		}

		if err := wav.DoSignal(writer, hi, pulseLen, freq); err != nil {
			return err
		}
		if err := wav.DoSignal(writer, lo, pulseLen, freq); err != nil {
			return err
		}
		mask >>= 1
	}
	return nil
}

func (t *TapeBlock) SaveSoundData(amplify bool, soundBuffer *bytes.Buffer, freq int) error {
	const (
		PULSELEN_PILOT            = 2168
		PULSELEN_SYNC1            = 667
		PULSELEN_SYNC2            = 735
		PULSELEN_SYNC3            = 954
		IMPULSNUMBER_PILOT_HEADER = 8063
		IMPULSNUMBER_PILOT_DATA   = 3223
	)

	var err error

	if t.Data == nil || len(*t.Data) == 0 {
		return fmt.Errorf("tape block has empty data")
	}

	var pilotImpulses int
	if (*t.Data)[0] < 128 {
		pilotImpulses = IMPULSNUMBER_PILOT_HEADER
	} else {
		pilotImpulses = IMPULSNUMBER_PILOT_DATA
	}

	var HI, LO byte
	if amplify {
		HI = 0xFF
		LO = 0x00
	} else {
		HI = 0xC0
		LO = 0x40
	}

	var signalState = HI

	for i := 0; i < pilotImpulses; i++ {
		if err = wav.DoSignal(soundBuffer, signalState, PULSELEN_PILOT, freq); err != nil {
			return err
		}

		if signalState == HI {
			signalState = LO
		} else {
			signalState = HI
		}
	}

	if signalState == LO {
		if err = wav.DoSignal(soundBuffer, LO, PULSELEN_PILOT, freq); err != nil {
			return err
		}
	}

	if err = wav.DoSignal(soundBuffer, HI, PULSELEN_SYNC1, freq); err != nil {
		return err
	}

	if err = wav.DoSignal(soundBuffer, LO, PULSELEN_SYNC2, freq); err != nil {
		return err
	}

	for _, d := range *t.Data {
		if err = writeDataByte(d, HI, LO, soundBuffer, freq); err != nil {
			return err
		}
	}

	if err = writeDataByte(t.Checksum, HI, LO, soundBuffer, freq); err != nil {
		return err
	}

	if err = wav.DoSignal(soundBuffer, HI, PULSELEN_SYNC3, freq); err != nil {
		return err
	}

	return nil
}

func ReadTapeBlock(reader io.Reader) (*TapeBlock, error) {
	var length int
	var err error
	var checksum byte

	length, err = zx.ReadZxShort(reader)
	if err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, fmt.Errorf("truncated TAP file")
		}
		return nil, err
	}

	if length == 0 {
		return nil, nil
	}

	if length < 2 || length > 0xFFFF {
		return nil, fmt.Errorf("wrong tape block length, may be non-tape format: %d", length)
	}

	var data []byte
	data, err = zx.ReadZxArray(reader, length-1)
	if err != nil {
		return nil, truncatedTapError(err)
	}

	checksum, err = zx.ReadZxByte(reader)
	if err != nil {
		return nil, truncatedTapError(err)
	}

	if checksumOf(data) != checksum {
		return nil, fmt.Errorf("tape block checksum mismatch")
	}

	return &TapeBlock{&data, checksum}, nil
}

func checksumOf(data []byte) byte {
	var checksum byte
	for _, value := range data {
		checksum ^= value
	}
	return checksum
}

func truncatedTapError(err error) error {
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return fmt.Errorf("truncated TAP file")
	}
	return err
}

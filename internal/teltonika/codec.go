package teltonika

import (
	"encoding/binary"
	"errors"
	"fmt"
	"go-teltonika/internal/models"
	"time"
)

const (
	Codec8         = 0x08
	Codec8Extended = 0x8E
)

func ParsePacket(data []byte) ([]models.TeltonikaRecord, byte, error) {
	if len(data) < 15 {
		return nil, 0, errors.New("packet too short")
	}

	// Preamble 00000000
	if binary.BigEndian.Uint32(data[0:4]) != 0 {
		return nil, 0, errors.New("invalid preamble")
	}

	dataLength := binary.BigEndian.Uint32(data[4:8])
	if uint32(len(data)) < dataLength+12 {
		return nil, 0, fmt.Errorf("data length mismatch: expected %d, got %d", dataLength+8, len(data))
	}

	codecID := data[8]
	if codecID != Codec8 && codecID != Codec8Extended {
		return nil, 0, fmt.Errorf("unsupported codec: 0x%02X", codecID)
	}

	recordCount1 := data[9]
	offset := 10
	var records []models.TeltonikaRecord

	for i := 0; i < int(recordCount1); i++ {
		record, nextOffset, err := parseRecord(data, offset, codecID)
		if err != nil {
			return nil, 0, err
		}
		records = append(records, record)
		offset = nextOffset
	}

	recordCount2 := data[offset]
	if recordCount1 != recordCount2 {
		return nil, 0, fmt.Errorf("record count mismatch: %d != %d", recordCount1, recordCount2)
	}

	// CRC is at data[offset+1 : offset+5] but we usually skip it for now or implement CRC check
	return records, recordCount1, nil
}

func parseRecord(data []byte, offset int, codecID byte) (models.TeltonikaRecord, int, error) {
	var record models.TeltonikaRecord

	// Timestamp (8 bytes)
	tsMs := binary.BigEndian.Uint64(data[offset : offset+8])
	record.Timestamp = time.Unix(0, int64(tsMs)*int64(time.Millisecond))
	offset += 8

	// Priority (1 byte)
	record.Priority = data[offset]
	offset++

	// GPS Element (15 bytes)
	record.Longitude = float64(int32(binary.BigEndian.Uint32(data[offset:offset+4]))) / 10000000.0
	offset += 4
	record.Latitude = float64(int32(binary.BigEndian.Uint32(data[offset:offset+4]))) / 10000000.0
	offset += 4
	record.Altitude = int16(binary.BigEndian.Uint16(data[offset : offset+2]))
	offset += 2
	record.Angle = binary.BigEndian.Uint16(data[offset : offset+2])
	offset += 2
	record.Satellites = data[offset]
	offset++
	record.Speed = binary.BigEndian.Uint16(data[offset : offset+2])
	offset += 2

	// I/O Elements
	record.IOElements = make(map[uint16]interface{})
	
	eventID, nextOffset, err := readIOValue(data, offset, codecID, 0) // eventID size depends on codec
	if err != nil {
		return record, 0, err
	}
	_ = eventID // event provider
	offset = nextOffset

	totalIO := 0
	if codecID == Codec8Extended {
		totalIO = int(binary.BigEndian.Uint16(data[offset : offset+2]))
		offset += 2
	} else {
		totalIO = int(data[offset])
		offset++
	}
	_ = totalIO

	// Read N1 (1-byte values)
	count, nextOffset, err := readIOCount(data, offset, codecID)
	offset = nextOffset
	for i := 0; i < count; i++ {
		id, val, nextOffset, err := readIOEntry(data, offset, codecID, 1)
		if err != nil {
			return record, 0, err
		}
		record.IOElements[id] = val
		offset = nextOffset
	}

	// Read N2 (2-byte values)
	count, nextOffset, err = readIOCount(data, offset, codecID)
	offset = nextOffset
	for i := 0; i < count; i++ {
		id, val, nextOffset, err := readIOEntry(data, offset, codecID, 2)
		if err != nil {
			return record, 0, err
		}
		record.IOElements[id] = val
		offset = nextOffset
	}

	// Read N4 (4-byte values)
	count, nextOffset, err = readIOCount(data, offset, codecID)
	offset = nextOffset
	for i := 0; i < count; i++ {
		id, val, nextOffset, err := readIOEntry(data, offset, codecID, 4)
		if err != nil {
			return record, 0, err
		}
		record.IOElements[id] = val
		offset = nextOffset
	}

	// Read N8 (8-byte values)
	count, nextOffset, err = readIOCount(data, offset, codecID)
	offset = nextOffset
	for i := 0; i < count; i++ {
		id, val, nextOffset, err := readIOEntry(data, offset, codecID, 8)
		if err != nil {
			return record, 0, err
		}
		record.IOElements[id] = val
		offset = nextOffset
	}

	// Read NX (Variable size for Codec 8 Extended)
	if codecID == Codec8Extended {
		count, nextOffset, err = readIOCount(data, offset, codecID)
		offset = nextOffset
		for i := 0; i < count; i++ {
			id := binary.BigEndian.Uint16(data[offset : offset+2])
			offset += 2
			length := binary.BigEndian.Uint16(data[offset : offset+2])
			offset += 2
			val := data[offset : offset+int(length)]
			record.IOElements[id] = val
			offset += int(length)
		}
	}

	return record, offset, nil
}

func readIOCount(data []byte, offset int, codecID byte) (int, int, error) {
	if codecID == Codec8Extended {
		return int(binary.BigEndian.Uint16(data[offset : offset+2])), offset + 2, nil
	}
	return int(data[offset]), offset + 1, nil
}

func readIOEntry(data []byte, offset int, codecID byte, valSize int) (uint16, interface{}, int, error) {
	var id uint16
	if codecID == Codec8Extended {
		id = binary.BigEndian.Uint16(data[offset : offset+2])
		offset += 2
	} else {
		id = uint16(data[offset])
		offset++
	}

	val, nextOffset, err := readIOValue(data, offset, codecID, valSize)
	return id, val, nextOffset, err
}

func readIOValue(data []byte, offset int, codecID byte, size int) (interface{}, int, error) {
	if size == 0 {
		// Used for EventID in Codec 8/8E
		if codecID == Codec8Extended {
			return binary.BigEndian.Uint16(data[offset : offset+2]), offset + 2, nil
		}
		return uint16(data[offset]), offset + 1, nil
	}

	switch size {
	case 1:
		return uint64(data[offset]), offset + 1, nil
	case 2:
		return uint64(binary.BigEndian.Uint16(data[offset : offset+2])), offset + 2, nil
	case 4:
		return uint64(binary.BigEndian.Uint32(data[offset : offset+4])), offset + 4, nil
	case 8:
		return binary.BigEndian.Uint64(data[offset : offset+8]), offset + 8, nil
	}
	return nil, offset, errors.New("invalid IO size")
}

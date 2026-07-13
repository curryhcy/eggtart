package ipregion

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
)

const (
	lanjingMagic       = 0x49504442
	lanjingVersion     = 3
	binarySearchHalves = 2
)

var errIPFormat = errors.New("IP format error")

type lanjingSegment struct {
	begin  uint32
	end    uint32
	region *lanjingRegion
}

type lanjingRegion struct {
	province     string
	provinceCode uint32
	city         string
	cityCode     uint32
	area         string
	areaCode     uint32
}

type lanjingDatabase struct {
	segments []lanjingSegment
}

func loadLanjingDatabaseFile(path string) (database, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open lanjing database: %w", err)
	}
	defer func() { _ = file.Close() }()
	db, err := loadLanjingDatabase(file)
	if err != nil {
		return nil, fmt.Errorf("load lanjing database: %w", err)
	}
	return db, nil
}

func loadLanjingDatabase(r io.Reader) (*lanjingDatabase, error) {
	reader := &binaryDatabaseReader{reader: bufio.NewReader(r)}
	magic, err := reader.readUint32()
	if err != nil {
		return nil, err
	}
	if magic != lanjingMagic {
		return nil, fmt.Errorf("invalid magic header: %x", magic)
	}
	version, err := reader.readUint16()
	if err != nil {
		return nil, err
	}
	if version != lanjingVersion {
		return nil, fmt.Errorf("unsupported database version: %d", version)
	}
	regions, err := readLanjingRegions(reader)
	if err != nil {
		return nil, err
	}
	segments, err := readLanjingSegments(reader, regions)
	if err != nil {
		return nil, err
	}
	return &lanjingDatabase{segments: segments}, nil
}

func readLanjingRegions(reader *binaryDatabaseReader) (map[uint32]*lanjingRegion, error) {
	count, err := reader.readUint16()
	if err != nil {
		return nil, err
	}
	regions := make(map[uint32]*lanjingRegion, count)
	for range count {
		region, readErr := reader.readRegion()
		if readErr != nil {
			return nil, readErr
		}
		addLanjingRegion(regions, region)
	}
	return regions, nil
}

func addLanjingRegion(regions map[uint32]*lanjingRegion, region *lanjingRegion) {
	if _, exists := regions[region.provinceCode]; !exists {
		regions[region.provinceCode] = &lanjingRegion{
			province: region.province, provinceCode: region.provinceCode,
		}
	}
	if region.cityCode != 0 {
		regions[region.cityCode] = &lanjingRegion{
			province: region.province, provinceCode: region.provinceCode,
			city: region.city, cityCode: region.cityCode,
		}
	}
	if region.areaCode != 0 {
		regions[region.areaCode] = region
	}
}

func readLanjingSegments(
	reader *binaryDatabaseReader,
	regions map[uint32]*lanjingRegion,
) ([]lanjingSegment, error) {
	count, err := reader.readUint32()
	if err != nil {
		return nil, err
	}
	segments := make([]lanjingSegment, 0, count)
	for range count {
		begin, readErr := reader.readUint32()
		if readErr != nil {
			return nil, readErr
		}
		end, readErr := reader.readUint32()
		if readErr != nil {
			return nil, readErr
		}
		code, readErr := reader.readUint32()
		if readErr != nil {
			return nil, readErr
		}
		region, exists := regions[code]
		if !exists {
			return nil, fmt.Errorf("region code %d not found", code)
		}
		segments = append(segments, lanjingSegment{begin: begin, end: end, region: region})
	}
	return segments, nil
}

func (d *lanjingDatabase) Lookup(ctx context.Context, ip string) (string, string, error) {
	select {
	case <-ctx.Done():
		return "", "", fmt.Errorf("lanjing lookup canceled: %w", ctx.Err())
	default:
	}
	addr := net.ParseIP(ip).To4()
	if addr == nil {
		return "", "", errIPFormat
	}
	segment := searchLanjingSegment(d.segments, binary.BigEndian.Uint32(addr))
	if segment == nil {
		return "", "", ErrDataNotExists
	}
	city := segment.region.city
	if city == "" {
		city = segment.region.area
	}
	return segment.region.province, city, nil
}

func searchLanjingSegment(segments []lanjingSegment, ip uint32) *lanjingSegment {
	low, high := 0, len(segments)-1
	for low <= high {
		mid := low + (high-low)/binarySearchHalves
		segment := &segments[mid]
		switch {
		case ip < segment.begin:
			high = mid - 1
		case ip > segment.end:
			low = mid + 1
		default:
			return segment
		}
	}
	return nil
}

type binaryDatabaseReader struct {
	reader io.Reader
}

func (r *binaryDatabaseReader) readUint16() (uint16, error) {
	var value uint16
	if err := binary.Read(r.reader, binary.BigEndian, &value); err != nil {
		return 0, fmt.Errorf("read uint16: %w", err)
	}
	return value, nil
}

func (r *binaryDatabaseReader) readUint32() (uint32, error) {
	var value uint32
	if err := binary.Read(r.reader, binary.BigEndian, &value); err != nil {
		return 0, fmt.Errorf("read uint32: %w", err)
	}
	return value, nil
}

func (r *binaryDatabaseReader) readString() (string, error) {
	length, err := r.readUint16()
	if err != nil {
		return "", err
	}
	value := make([]byte, length)
	if _, err := io.ReadFull(r.reader, value); err != nil {
		return "", fmt.Errorf("read string payload: %w", err)
	}
	return string(value), nil
}

func (r *binaryDatabaseReader) readNameAndCode() (string, uint32, error) {
	name, err := r.readString()
	if err != nil {
		return "", 0, err
	}
	code, err := r.readUint32()
	return name, code, err
}

func (r *binaryDatabaseReader) readRegion() (*lanjingRegion, error) {
	province, provinceCode, err := r.readNameAndCode()
	if err != nil {
		return nil, err
	}
	city, cityCode, err := r.readNameAndCode()
	if err != nil {
		return nil, err
	}
	area, areaCode, err := r.readNameAndCode()
	if err != nil {
		return nil, err
	}
	return &lanjingRegion{
		province: province, provinceCode: provinceCode,
		city: city, cityCode: cityCode, area: area, areaCode: areaCode,
	}, nil
}

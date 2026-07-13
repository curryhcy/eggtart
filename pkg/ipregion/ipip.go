package ipregion

import (
	"context"
	"fmt"
	"slices"

	"github.com/ipipdotnet/ipdb-go"
)

const ipipLanguage = "CN"

type ipipDatabase struct {
	db *ipdb.City
}

func loadIPIPDatabaseFile(path string) (database, error) {
	db, err := ipdb.NewCity(path)
	if err != nil {
		return nil, fmt.Errorf("open IPIP database: %w", err)
	}
	if !db.IsIPv4() {
		return nil, fmt.Errorf("IPIP database does not support IPv4")
	}
	if !slices.Contains(db.Languages(), ipipLanguage) {
		return nil, fmt.Errorf("IPIP database does not support Chinese")
	}
	return &ipipDatabase{db: db}, nil
}

func (d *ipipDatabase) Lookup(ctx context.Context, ip string) (string, string, error) {
	select {
	case <-ctx.Done():
		return "", "", fmt.Errorf("IPIP lookup canceled: %w", ctx.Err())
	default:
	}
	info, err := d.db.FindInfo(ip, ipipLanguage)
	if err != nil {
		return "", "", fmt.Errorf("query IPIP database: %w", err)
	}
	return info.RegionName, info.CityName, nil
}

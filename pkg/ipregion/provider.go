package ipregion

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/rs/zerolog/log"
)

const (
	lanjingDatabaseFilename = "lanjing_ip.bin"
	ipipDatabaseFilename    = "ipip_free.ipdb"
)

var ErrDataNotExists = errors.New("IP address data not found")

type database interface {
	Lookup(ctx context.Context, ip string) (province string, city string, err error)
}

// Provider resolves IPv4 addresses with a primary database and a fallback database.
type Provider struct {
	primary  database
	fallback database
}

var (
	defaultProviderOnce sync.Once
	defaultProvider     *Provider
)

// GetAddress returns "省份 城市" for an IPv4 address, or an empty string when both databases miss.
func GetAddress(ctx context.Context, ip string) string {
	defaultProviderOnce.Do(func() {
		defaultProvider = newDefaultProvider()
	})
	return defaultProvider.GetAddress(ctx, ip)
}

func newDefaultProvider() *Provider {
	lanjingPath := defaultDataPath(lanjingDatabaseFilename)
	ipipPath := defaultDataPath(ipipDatabaseFilename)
	primary, err := loadLanjingDatabaseFile(lanjingPath)
	if err != nil {
		log.Error().Err(err).Str("path", lanjingPath).Msg("load lanjing IP database failed")
	}
	fallback, err := loadIPIPDatabaseFile(ipipPath)
	if err != nil {
		log.Error().Err(err).Str("path", ipipPath).Msg("load IPIP database failed")
	}
	return newProvider(primary, fallback)
}

func newProvider(primary, fallback database) *Provider {
	return &Provider{primary: primary, fallback: fallback}
}

func (p *Provider) GetAddress(ctx context.Context, ip string) string {
	parsed := net.ParseIP(strings.TrimSpace(ip))
	if parsed == nil || parsed.To4() == nil || parsed.IsPrivate() {
		return ""
	}
	if province, city, err, ok := lookupDatabase(ctx, p.primary, ip); ok {
		return formatAddress(province, city)
	} else if err != nil {
		log.Warn().Err(err).Str("source", "lanjing").Str("ip", ip).Msg("IP address lookup failed")
	}
	if province, city, err, ok := lookupDatabase(ctx, p.fallback, ip); ok {
		return formatAddress(province, city)
	} else if err != nil {
		log.Warn().Err(err).Str("source", "ipip").Str("ip", ip).Msg("IP address lookup failed")
	}
	return ""
}

func lookupDatabase(ctx context.Context, db database, ip string) (string, string, error, bool) {
	if db == nil {
		return "", "", nil, false
	}
	province, city, err := db.Lookup(ctx, ip)
	province = strings.TrimSpace(province)
	city = strings.TrimSpace(city)
	return province, city, err, err == nil && province != "" && city != ""
}

func formatAddress(province, city string) string {
	province = strings.TrimSpace(province)
	city = strings.TrimSpace(city)
	if province == "" || city == "" {
		return ""
	}
	if province == city {
		return province
	}
	return province + " " + city
}

func defaultDataPath(filename string) string {
	relativePath := filepath.Join("data", "ipregion", filename)
	if _, err := os.Stat(relativePath); err == nil {
		return relativePath
	}
	_, sourceFile, _, ok := runtime.Caller(0)
	if ok {
		return filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", "..", relativePath))
	}
	return relativePath
}

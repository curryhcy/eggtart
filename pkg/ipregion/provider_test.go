package ipregion

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProviderLookupPriorityAndFallback(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		primary      lookupResult
		fallback     lookupResult
		want         string
		wantPrimary  int
		wantFallback int
	}{
		{
			name: "primary hit skips fallback", primary: lookupResult{province: "广东省", city: "深圳市"},
			fallback: lookupResult{province: "北京市", city: "北京市"}, want: "广东省 深圳市",
			wantPrimary: 1, wantFallback: 0,
		},
		{
			name: "primary error falls back", primary: lookupResult{err: errors.New("primary miss")},
			fallback: lookupResult{province: "江苏省", city: "南京市"}, want: "江苏省 南京市",
			wantPrimary: 1, wantFallback: 1,
		},
		{
			name: "empty primary province falls back", primary: lookupResult{city: "深圳市"},
			fallback: lookupResult{province: "广东省", city: "广州市"}, want: "广东省 广州市",
			wantPrimary: 1, wantFallback: 1,
		},
		{
			name: "empty primary city falls back", primary: lookupResult{province: "广东省"},
			fallback: lookupResult{province: "广东省", city: "珠海市"}, want: "广东省 珠海市",
			wantPrimary: 1, wantFallback: 1,
		},
		{
			name: "both miss returns empty", primary: lookupResult{err: errors.New("primary miss")},
			fallback: lookupResult{err: errors.New("fallback miss")}, want: "",
			wantPrimary: 1, wantFallback: 1,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			primary := &fakeDatabase{result: test.primary}
			fallback := &fakeDatabase{result: test.fallback}
			provider := newProvider(primary, fallback)

			require.Equal(t, test.want, provider.GetAddress(context.Background(), "203.0.113.8"))
			require.Equal(t, test.wantPrimary, primary.calls)
			require.Equal(t, test.wantFallback, fallback.calls)
		})
	}
}

func TestProviderInvalidUnsupportedAndPrivateIPReturnEmpty(t *testing.T) {
	t.Parallel()
	for _, ip := range []string{"not-an-ip", "2001:db8::1", "10.0.0.1"} {
		t.Run(ip, func(t *testing.T) {
			t.Parallel()
			provider := newProvider(
				&fakeDatabase{result: lookupResult{err: ErrDataNotExists}},
				&fakeDatabase{result: lookupResult{err: ErrDataNotExists}},
			)
			require.Empty(t, provider.GetAddress(context.Background(), ip))
		})
	}
}

func TestFormatAddress(t *testing.T) {
	t.Parallel()
	require.Equal(t, "广东省 深圳市", formatAddress(" 广东省 ", " 深圳市 "))
	require.Equal(t, "北京市", formatAddress("北京市", "北京市"))
	require.Empty(t, formatAddress("", ""))
}

func TestRealDatabaseFilesLoadAndResolve(t *testing.T) {
	t.Parallel()
	_, currentFile, _, ok := runtime.Caller(0)
	require.True(t, ok)
	dataDir := filepath.Join(filepath.Dir(currentFile), "..", "..", "data", "ipregion")
	primary, err := loadLanjingDatabaseFile(filepath.Join(dataDir, lanjingDatabaseFilename))
	require.NoError(t, err)
	fallback, err := loadIPIPDatabaseFile(filepath.Join(dataDir, ipipDatabaseFilename))
	require.NoError(t, err)

	provider := newProvider(primary, fallback)
	require.NotEmpty(t, provider.GetAddress(context.Background(), "114.114.114.114"))
}

type lookupResult struct {
	province string
	city     string
	err      error
}

type fakeDatabase struct {
	result lookupResult
	calls  int
}

func (f *fakeDatabase) Lookup(_ context.Context, _ string) (string, string, error) {
	f.calls++
	return f.result.province, f.result.city, f.result.err
}

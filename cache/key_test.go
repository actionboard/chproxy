package cache

import (
	"sync/atomic"
	"testing"
)

func TestKeyString(t *testing.T) {
	testCases := []struct {
		key      *Key
		expected string
	}{
		{
			key: &Key{
				Query:   []byte("SELECT 1 FROM system.numbers LIMIT 10"),
				Version: 2,
			},
			expected: "9447ed46f112937ae66e01b7841ba1a2",
		},
		{
			key: &Key{
				Query:          []byte("SELECT 1 FROM system.numbers LIMIT 10"),
				AcceptEncoding: "gzip",
				Version:        2,
			},
			expected: "e3de7662022959c39baf0f239e9448d2",
		},
		{
			key: &Key{
				Query:          []byte("SELECT 1 FROM system.numbers LIMIT 10"),
				AcceptEncoding: "gzip",
				DefaultFormat:  "JSON",
				Version:        2,
			},
			expected: "e5309f05d139a31d7b7af5c03cae1eff",
		},
		{
			key: &Key{
				Query:          []byte("SELECT 1 FROM system.numbers LIMIT 10"),
				AcceptEncoding: "gzip",
				DefaultFormat:  "JSON",
				Database:       "foobar",
				Version:        2,
			},
			expected: "782638623e1268e532cec8b047d4166c",
		},
		{
			key: &Key{
				Query:          []byte("SELECT 1 FROM system.numbers LIMIT 10"),
				AcceptEncoding: "gzip",
				DefaultFormat:  "JSON",
				Database:       "foobar",
				Namespace:      "ns123",
				Version:        2,
			},
			expected: "33bfe4769774d27e92de17092fd58212",
		},
		{
			key: &Key{
				Query:          []byte("SELECT 1 FROM system.numbers LIMIT 10"),
				AcceptEncoding: "gzip",
				DefaultFormat:  "JSON",
				Database:       "foobar",
				Compress:       "1",
				Namespace:      "ns123",
				Version:        2,
			},
			expected: "a6b7970cd1121d693b2e4290e274924f",
		},
		{
			key: &Key{
				Query:       []byte("SELECT * FROM {table_name:Identifier} LIMIT 10"),
				QueryParams: "param_table_name=foo",
				Version:     3,
			},
			expected: "0c2865c4e12a6a52888999f57ba2d15e",
		},
		{
			key: &Key{
				Query:       []byte("SELECT * FROM {table_name:Identifier} LIMIT 10"),
				QueryParams: "param_table_name=bar",
				Version:     3,
			},
			expected: "f7beb1291575e94573f41af2f7055173",
		},
		{
			key: &Key{
				Query:              []byte("SELECT * FROM {table_name:Identifier} LIMIT 10"),
				QueryParams:        "param_table_name=bar",
				Version:            3,
				UserCredentialHash: "234324",
			},
			expected: "fb623c7b9cde9ccba8486857e9989868",
		},
		{
			key: &Key{
				Query:                 []byte("SELECT 1 FROM system.numbers LIMIT 10"),
				AcceptEncoding:        "gzip",
				ClientProtocolVersion: "54460",
				DefaultFormat:         "JSON",
				Database:              "foobar",
				Version:               5,
			},
			expected: "698024111863fd122f9339b2b565b6da",
		},
	}

	for _, tc := range testCases {
		s := tc.key.String()
		if !cachefileRegexp.MatchString(s) {
			t.Fatalf("invalid key string format: %q", s)
		}
		if s != tc.expected {
			t.Fatalf("unexpected key string: %q; expecting: %q", s, tc.expected)
		}
	}
}

var Sink uint32

func BenchmarkKeyString(b *testing.B) {
	k := Key{
		Query:          []byte("SELECT 1 FROM system.numbers LIMIT 10"),
		AcceptEncoding: "gzip",
		DefaultFormat:  "JSON",
		Database:       "foobar",
	}
	b.RunParallel(func(pb *testing.PB) {
		n := 0
		for pb.Next() {
			s := k.String()
			n += len(s)
		}
		atomic.AddUint32(&Sink, uint32(n))
	})
}

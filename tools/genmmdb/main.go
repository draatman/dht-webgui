package main

import (
	"bytes"
	"fmt"
	"net"
	"net/netip"
	"os"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
)

func toMap(in map[string]any) mmdbtype.Map {
	out := make(mmdbtype.Map, len(in))
	for k, v := range in {
		switch val := v.(type) {
		case string:
			out[mmdbtype.String(k)] = mmdbtype.String(val)
		case float64:
			out[mmdbtype.String(k)] = mmdbtype.Float64(val)
		case map[string]string:
			m := make(mmdbtype.Map, len(val))
			for mk, mv := range val {
				m[mmdbtype.String(mk)] = mmdbtype.String(mv)
			}
			out[mmdbtype.String(k)] = m
		case map[string]any:
			out[mmdbtype.String(k)] = toMap(val)
		case uint:
			out[mmdbtype.String(k)] = mmdbtype.Uint32(val)
		case []any:
			slice := make(mmdbtype.Slice, 0, len(val))
			for _, item := range val {
				if mm, ok := item.(map[string]any); ok {
					slice = append(slice, toMap(mm))
				}
			}
			out[mmdbtype.String(k)] = slice
		}
	}
	return out
}

func main() {
	kind := "city"
	if len(os.Args) > 1 {
		kind = os.Args[1]
	}

	dbType := "GeoLite2-City"
	if kind == "asn" {
		dbType = "GeoLite2-ASN"
	}

	w, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType:            dbType,
		RecordSize:              24,
		IncludeReservedNetworks: true,
	})
	if err != nil {
		panic(err)
	}

	_, network, _ := net.ParseCIDR("145.0.0.0/8")

	if kind == "asn" {
		rec := map[string]any{
			"autonomous_system_number":       uint(64500),
			"autonomous_system_organization": "Example ISP B.V.",
		}
		if err := w.Insert(network, toMap(rec)); err != nil {
			panic(err)
		}
	} else {
		rec := map[string]any{
			"country": map[string]any{
				"iso_code": "NL",
				"names":    map[string]string{"en": "Netherlands"},
			},
			"city": map[string]any{
				"names": map[string]string{"en": "Amsterdam"},
			},
			"location": map[string]any{
				"latitude":  52.374,
				"longitude": 4.8897,
				"time_zone": "Europe/Amsterdam",
			},
		}
		if err := w.Insert(network, toMap(rec)); err != nil {
			panic(err)
		}
	}

	var buf bytes.Buffer
	if _, err := w.WriteTo(&buf); err != nil {
		panic(err)
	}

	out := fmt.Sprintf("/tmp/test-%s.mmdb", kind)
	if err := os.WriteFile(out, buf.Bytes(), 0o644); err != nil {
		panic(err)
	}

	_ = netip.MustParseAddr("1.1.1.1")
	fmt.Println("wrote", out, buf.Len(), "bytes")
}

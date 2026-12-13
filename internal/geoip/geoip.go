package geoip

import (
	"errors"
	"fmt"
	"net"

	"github.com/oschwald/geoip2-golang"
)

type Lookup struct {
	cityDB *geoip2.Reader
	asnDB  *geoip2.Reader
}

type Info struct {
	Country string  `json:"country,omitempty"`
	ASN     string  `json:"asn,omitempty"`
	ISP     string  `json:"isp,omitempty"`
	Lat     float64 `json:"lat,omitempty"`
	Lon     float64 `json:"lon,omitempty"`
}

func New(cityDBPath, asnDBPath string) (*Lookup, error) {
	l := &Lookup{}
	var errs []error
	if cityDBPath != "" {
		reader, err := geoip2.Open(cityDBPath)
		if err != nil {
			errs = append(errs, fmt.Errorf("city database: %w", err))
		} else {
			l.cityDB = reader
		}
	}
	if asnDBPath != "" {
		reader, err := geoip2.Open(asnDBPath)
		if err != nil {
			errs = append(errs, fmt.Errorf("ASN database: %w", err))
		} else {
			l.asnDB = reader
		}
	}
	return l, errors.Join(errs...)
}

func (l *Lookup) Close() error {
	if l.cityDB != nil {
		l.cityDB.Close()
	}
	if l.asnDB != nil {
		l.asnDB.Close()
	}
	return nil
}

func (l *Lookup) Lookup(ipStr string) *Info {
	if l == nil {
		return nil
	}
	ip := net.ParseIP(ipStr)
	if ip == nil || ip.IsPrivate() || ip.IsLoopback() || ip.IsUnspecified() {
		return nil
	}
	info := &Info{}

	if l.cityDB != nil {
		city, err := l.cityDB.City(ip)
		if err == nil {
			if city.Country.IsoCode != "" {
				info.Country = city.Country.IsoCode
			}
			info.Lat = city.Location.Latitude
			info.Lon = city.Location.Longitude
		}
	}

	if l.asnDB != nil {
		if asn, err := l.asnDB.ASN(ip); err == nil {
			info.ISP = asn.AutonomousSystemOrganization
			if asn.AutonomousSystemNumber > 0 {
				info.ASN = fmt.Sprintf("AS%d", asn.AutonomousSystemNumber)
			}
		}
	}

	return info
}

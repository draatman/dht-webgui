package geoip

import (
	"net"

	"github.com/oschwald/geoip2-golang"
)

type Lookup struct {
	cityDB  *geoip2.Reader
	asnDB   *geoip2.Reader
}

type Info struct {
	Country string  `json:"country,omitempty"`
	ISP     string  `json:"isp,omitempty"`
	Lat     float64 `json:"lat,omitempty"`
	Lon     float64 `json:"lon,omitempty"`
}

func New(cityDBPath, asnDBPath string) (*Lookup, error) {
	l := &Lookup{}

	var err error
	if cityDBPath != "" {
		l.cityDB, err = geoip2.Open(cityDBPath)
		if err != nil {
			return nil, err
		}
	}
	if asnDBPath != "" {
		l.asnDB, err = geoip2.Open(asnDBPath)
		if err != nil {
			return nil, err
		}
	}

	return l, nil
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
	ip := net.ParseIP(ipStr)
	if ip == nil {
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
		asn, err := l.asnDB.ASN(ip)
		if err == nil {
			info.ISP = asn.AutonomousSystemOrganization
		}
	}

	return info
}
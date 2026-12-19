// Copyright (C) 2021-2026 Shizun Ge
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.
//

package geoip

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pierrre/geohash"
)

func withInternetData(t *testing.T, handler http.HandlerFunc) {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	saved := internetDataBaseUrl
	internetDataBaseUrl = server.URL + "/"
	t.Cleanup(func() { internetDataBaseUrl = saved })
}

func TestInternetDataWithoutKey(t *testing.T) {
	withInternetData(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/3.80.0.1" || r.Header.Get("Authorization") != "" {
			t.Errorf("unexpected request %v, Authorization %q", r.URL.Path, r.Header.Get("Authorization"))
		}
		w.Write([]byte(`{"ip":"3.80.0.1","location":{"country":"US","country_name":"United States","timezone":"America/New_York"}}`))
	})
	gh, country, location, err := GeohashAndLocation("3.80.0.1", GeoOption{GeoipSupplier: "internetdata"})
	if err != nil {
		t.Fatal(err)
	}
	us := countryToLocation["US"]
	if want := geohash.EncodeAuto(us.Latitude, us.Longitude); gh != want {
		t.Errorf("geohash %v, want the capital's %v", gh, want)
	}
	if country != "United States" || location != "United States" {
		t.Errorf("country %q, location %q", country, location)
	}
}

func TestInternetDataWithKey(t *testing.T) {
	withInternetData(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("Authorization %q", r.Header.Get("Authorization"))
		}
		w.Write([]byte(`{"ip":"8.8.8.8","location":{"country":"US","country_name":"United States","region":"California","city":"Mountain View","latitude":37.38605,"longitude":-122.08385}}`))
	})
	gh, country, location, err := GeohashAndLocation("8.8.8.8", GeoOption{GeoipSupplier: "internetdata", InternetDataApiKey: "test-key"})
	if err != nil {
		t.Fatal(err)
	}
	if want := geohash.EncodeAuto(37.38605, -122.08385); gh != want {
		t.Errorf("geohash %v, want %v", gh, want)
	}
	if country != "United States" || location != "United States, California, Mountain View" {
		t.Errorf("country %q, location %q", country, location)
	}
}

func TestInternetDataError(t *testing.T) {
	withInternetData(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"invalid API key"}`))
	})
	gh, country, location, err := GeohashAndLocation("8.8.8.8", GeoOption{GeoipSupplier: "internetdata", InternetDataApiKey: "bad"})
	if err == nil || gh != "s000" || country != "Unknown" || location != "Unknown" {
		t.Errorf("got %v, %v, %v, %v", gh, country, location, err)
	}
}

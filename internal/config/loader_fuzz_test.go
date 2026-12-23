package config

import "testing"

func FuzzParseConfig(f *testing.F) {
	f.Add([]byte(`version: "1"
services:
  - name: api
    upstreams:
      - url: "http://127.0.0.1:3001"
routes:
  - name: r1
    path: "/api"
    service: api
`))
	f.Add([]byte(`{"version":"1","services":[],"routes":[]}`))
	f.Add([]byte(`not: [valid: yaml`))

	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = Parse(data, ".yaml")
		_, _ = Parse(data, ".json")
	})
}

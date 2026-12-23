package security

import (
	"net/http"
	"strings"
)

var wafSignatures = []string{
	"' or '1'='1",
	"union select",
	"<script",
	"../..",
	"%2e%2e%2f",
	"drop table",
}

// CheckWAF inspects the request URI and query string against baseline WAF signatures.
// Returns true and the matched rule if the request should be blocked.
func CheckWAF(r *http.Request) (blocked bool, rule string) {
	target := strings.ToLower(r.URL.RequestURI())
	for _, sig := range wafSignatures {
		if strings.Contains(target, sig) {
			return true, sig
		}
	}
	return false, ""
}

package router

import (
	"net/http"
	"regexp"
	"sort"
	"strings"

	"github.com/blossam/blossam-api-gateway/internal/config"
)

// CompiledRoute holds a pre-compiled route definition for fast matching.
type CompiledRoute struct {
	Name    string
	Host    string
	Path    string
	Match   string
	Methods map[string]struct{}
	Headers map[string]string
	Service string
	Regex   *regexp.Regexp
}

// Router evaluates incoming HTTP requests against compiled routes.
// Matching priority: exact → longest prefix → regex.
type Router struct {
	exact  []CompiledRoute
	prefix []CompiledRoute
	regex  []CompiledRoute
}

// New builds an immutable Router from configured routes.
func New(routes []config.Route) (*Router, error) {
	r := &Router{}
	for _, rt := range routes {
		cr := CompiledRoute{
			Name:    rt.Name,
			Host:    strings.ToLower(rt.Host),
			Path:    rt.Path,
			Match:   rt.Match,
			Headers: rt.Headers,
			Service: rt.Service,
		}
		if len(rt.Methods) > 0 {
			cr.Methods = make(map[string]struct{}, len(rt.Methods))
			for _, m := range rt.Methods {
				cr.Methods[strings.ToUpper(m)] = struct{}{}
			}
		}

		switch rt.Match {
		case "exact":
			r.exact = append(r.exact, cr)
		case "regex":
			re, err := regexp.Compile(rt.Path)
			if err != nil {
				return nil, err
			}
			cr.Regex = re
			r.regex = append(r.regex, cr)
		default:
			r.prefix = append(r.prefix, cr)
		}
	}

	sort.Slice(r.prefix, func(i, j int) bool {
		return len(r.prefix[i].Path) > len(r.prefix[j].Path)
	})

	return r, nil
}

// Match returns the first route matching the given HTTP request.
func (r *Router) Match(req *http.Request) (*CompiledRoute, bool) {
	host := stripPort(strings.ToLower(req.Host))
	path := req.URL.Path

	for i := range r.exact {
		if matchesMeta(&r.exact[i], req, host) && path == r.exact[i].Path {
			return &r.exact[i], true
		}
	}
	for i := range r.prefix {
		if matchesMeta(&r.prefix[i], req, host) && strings.HasPrefix(path, r.prefix[i].Path) {
			return &r.prefix[i], true
		}
	}
	for i := range r.regex {
		if matchesMeta(&r.regex[i], req, host) && r.regex[i].Regex.MatchString(path) {
			return &r.regex[i], true
		}
	}
	return nil, false
}

func matchesMeta(rt *CompiledRoute, req *http.Request, host string) bool {
	if rt.Host != "" && rt.Host != host {
		return false
	}
	if len(rt.Methods) > 0 {
		if _, ok := rt.Methods[strings.ToUpper(req.Method)]; !ok {
			return false
		}
	}
	for k, v := range rt.Headers {
		if req.Header.Get(k) != v {
			return false
		}
	}
	return true
}

func stripPort(host string) string {
	if idx := strings.IndexByte(host, ':'); idx != -1 {
		return host[:idx]
	}
	return host
}

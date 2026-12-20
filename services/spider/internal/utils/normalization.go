package utils

import (
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

var (
	// Pagination and sort parameters generate unbounded near-duplicate URLs.
	disallowQueryParams = []string{
		"sort", "page", "filter", "q", "search",
	}

	langSubdomainDomains = []string{
		"wikipedia.org",
		"wikibooks.org",
		"wikivoyage.org",
	}

	languageSubtagRE = regexp.MustCompile(`^[a-z]{2,8}(-[a-z]{2,8}){0,2}$`)
)

func NormalizeUrl(raw string, baseHost string) (string, bool) {
	return CanonicalizeUrl(raw, baseHost)
}

func CanonicalizeUrl(raw string, baseHost string) (string, bool) {
	if !utf8.ValidString(raw) || strings.HasPrefix(raw, "#") {
		return "", false
	}

	u, err := url.Parse(raw)
	if err != nil {
		return "", false
	}

	hadTrailingSlash := strings.HasSuffix(u.Path, "/")
	u.Path = path.Clean("/" + u.Path)
	if u.Path == "/" {
		u.Path = ""
	}

	normalizeURLParts(u, baseHost, hadTrailingSlash)
	return u.String(), true
}

func isValidQueryParam(q string) bool {
	return !slices.Contains(disallowQueryParams, q)
}

func normalizeURLParts(u *url.URL, baseHost string, hadTrailingSlash bool) {
	u.Scheme = "https"

	if u.Host == "" && baseHost != "" {
		u.Host = baseHost
	}

	u.Host = strings.TrimPrefix(strings.ToLower(u.Host), "www.")

	forceEnglishSubdomain(u)

	u.Fragment = ""

	if u.RawQuery != "" {
		q := u.Query()
		for k := range q {
			if !isValidQueryParam(k) {
				delete(q, k)
			}
		}
		u.RawQuery = q.Encode()
	}

	if hadTrailingSlash && u.Path != "" && !strings.HasSuffix(u.Path, "/") {
		if len(u.Query()) > 0 || strings.Contains(u.Path, ".") {
			u.Path += "/"
		}
	}
}

func forceEnglishSubdomain(u *url.URL) {
	u.Host = strings.ToLower(u.Host)
	u.Host = strings.TrimPrefix(u.Host, "www.")

	for _, d := range langSubdomainDomains {
		if u.Host == d || strings.HasSuffix(u.Host, "."+d) {
			foldLangSubdomain(u)
			return
		}
	}
}

func foldLangSubdomain(u *url.URL) {
	hostParts := strings.Split(u.Host, ".")
	if len(hostParts) < 3 {
		return
	}

	potentialLang := hostParts[0]
	if potentialLang != "en" && languageSubtagRE.MatchString(potentialLang) {
		u.Host = "en." + strings.Join(hostParts[1:], ".")
	}
}

func NormalizeUrls(raws []string, baseHost string) []string {
	return CanonicalizeUrls(raws, baseHost)
}

func CanonicalizeUrls(raws []string, baseHost string) []string {
	result := make([]string, 0, len(raws))
	for _, raw := range raws {
		if norm, ok := CanonicalizeUrl(raw, baseHost); ok {
			result = append(result, norm)
		}
	}
	return result
}

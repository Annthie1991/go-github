// Package github contains a standalone pagination prototype.
package github

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ListOptions specifies page navigation. A zero PerPage leaves the server default unchanged.
type ListOptions struct {
	Page int `url:"page,omitempty"`
	PerPage int `url:"per_page,omitempty"`
}

// AddOptions merges nonzero pagination options with existing URL parameters.
func AddOptions(raw string, opts ListOptions) (string, error) {
	u, err := url.Parse(raw)
	if err != nil { return "", err }
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil { return "", err }
	if opts.Page != 0 { q.Set("page", strconv.Itoa(opts.Page)) }
	if opts.PerPage != 0 { q.Set("per_page", strconv.Itoa(opts.PerPage)) }
	u.RawQuery = q.Encode()
	return u.String(), nil
}

type Response struct {
	FirstPage, PrevPage, NextPage, LastPage int
	// NextPerPage is zero when the next link does not specify a valid page size.
	NextPerPage int
}

func positive(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 { return 0 }
	return n
}

// ParsePagination extracts page numbers independently of the page-size parameter.
func ParsePagination(h http.Header) Response {
	var r Response
	for _, line := range h.Values("Link") {
		for _, part := range strings.Split(line, ",") {
			part = strings.TrimSpace(part)
			if !strings.HasPrefix(part, "<") { continue }
			end := strings.IndexByte(part, '>')
			if end < 0 { continue }
			u, err := url.Parse(part[1:end])
			if err != nil { continue }
			q, err := url.ParseQuery(u.RawQuery)
			if err != nil { continue }
			page := positive(q.Get("page"))
			if page == 0 { continue }
			for _, param := range strings.Split(part[end+1:], ";") {
				k, v, ok := strings.Cut(strings.TrimSpace(param), "=")
				if !ok || !strings.EqualFold(strings.TrimSpace(k), "rel") { continue }
				for _, rel := range strings.Fields(strings.Trim(strings.TrimSpace(v), "\"")) {
					switch rel {
					case "first": r.FirstPage = page
					case "prev": r.PrevPage = page
					case "next": r.NextPage, r.NextPerPage = page, positive(q.Get("per_page"))
					case "last": r.LastPage = page
					}
				}
			}
		}
	}
	return r
}

// NextOptions retains the caller's page size unless the server supplies one.
func (r Response) NextOptions(opts ListOptions) (ListOptions, bool) {
	if r.NextPage == 0 { return opts, false }
	opts.Page = r.NextPage
	if r.NextPerPage > 0 { opts.PerPage = r.NextPerPage }
	return opts, true
}

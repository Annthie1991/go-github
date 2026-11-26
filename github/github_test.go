package github

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestAddOptions(t *testing.T) {
	for _, tc := range []struct{ opts ListOptions; want string }{
		{ListOptions{Page:1}, "/items?page=1&state=open"},
		{ListOptions{Page:2, PerPage:50}, "/items?page=2&per_page=50&state=open"},
	} {
		got, err := AddOptions("/items?state=open", tc.opts)
		if err != nil || got != tc.want { t.Fatalf("got %q, %v; want %q", got, err, tc.want) }
	}
	got, err := AddOptions("/items?per_page=50&page=1", ListOptions{Page:2})
	if err != nil || got != "/items?page=2&per_page=50" { t.Fatalf("got %q, %v", got, err) }
}

func TestParsePagination(t *testing.T) {
	h := http.Header{}
	h.Add("Link", `<https://example.test/items?page=1>; rel="first", <https://example.test/items?page=2&per_page=0>; rel="prev"`)
	h.Add("Link", `<https://example.test/items?page=4&per_page=30>; rel="next", <https://example.test/items?page=5>; rel="last"`)
	got := ParsePagination(h)
	if got != (Response{FirstPage:1, PrevPage:2, NextPage:4, LastPage:5, NextPerPage:30}) { t.Fatalf("unexpected response: %+v", got) }
	h = http.Header{"Link": {`</items?page=2>; rel="next"`}}
	opts, ok := ParsePagination(h).NextOptions(ListOptions{Page:1, PerPage:50})
	if !ok || opts != (ListOptions{Page:2, PerPage:50}) { t.Fatalf("unexpected options: %+v", opts) }
}

func TestMultiPage(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("state") != "open" { http.Error(w, "lost filter", 400); return }
		switch q.Get("page") {
		case "1":
			if q.Has("per_page") { http.Error(w, "expected default", 400); return }
			w.Header().Set("Link", `</items?page=2&per_page=30>; rel="next"`)
		case "2":
			if q.Get("per_page") != "30" { http.Error(w, "lost page size", 400); return }
		default: http.Error(w, "unexpected page", 400); return
		}
		fmt.Fprintln(w, "[]")
	}))
	defer s.Close()
	opts := ListOptions{Page:1}
	for i := 1; i <= 2; i++ {
		raw, err := AddOptions(s.URL+"/items?state=open", opts)
		if err != nil { t.Fatal(err) }
		if _, err := url.Parse(raw); err != nil { t.Fatal(err) }
		resp, err := s.Client().Get(raw)
		if err != nil { t.Fatal(err) }
		resp.Body.Close()
		if resp.StatusCode != 200 { t.Fatalf("page %d: %d", i, resp.StatusCode) }
		next, ok := ParsePagination(resp.Header).NextOptions(opts)
		if ok != (i == 1) { t.Fatalf("unexpected continuation on page %d", i) }
		opts = next
	}
}

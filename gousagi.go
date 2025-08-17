package gousagi

import (
	"net/http"
	"strings"
)

type Context struct {
	Writer  http.ResponseWriter
	Request *http.Request
	Params  map[string]any
}

type HandlerFunc func(*Context)

type route struct {
	method  string
	pattern string
	handler HandlerFunc
}

type Gousagi struct {
	routes []route
}

func New() *Gousagi {
	return &Gousagi{routes: []route{}}
}

func (g *Gousagi) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	for _, rt := range g.routes {
		if r.Method == rt.method {
			params, ok := match(rt.pattern, r.URL.Path)
			if ok {
				ctx := &Context{Writer: w, Request: r, Params: params}
				rt.handler(ctx)
				return
			}
		}
	}
	http.NotFound(w, r)
}

func (g *Gousagi) Run(addr string) {
	http.ListenAndServe(addr, g)
}

func match(pattern, path string) (map[string]any, bool) {
	pSeg := strings.Split(pattern, "/")
	uSeg := strings.Split(path, "/")

	if len(pSeg) != len(uSeg) {
		return nil, false
	}

	params := make(map[string]any)
	for i := range pSeg {
		if strings.HasPrefix(pSeg[i], ":") {
			key := pSeg[i][1:]
			params[key] = uSeg[i]
		} else if pSeg[i] != uSeg[i] {
			return nil, false
		}
	}
	return params, true
}

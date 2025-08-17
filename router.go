package gousagi

func (g *Gousagi) Handle(method, pattern string, handler HandlerFunc) *Gousagi {
	g.routes = append(g.routes, route{method, pattern, handler})
	return g
}

func (g *Gousagi) Get(pattern string, handler HandlerFunc) *Gousagi {
	return g.Handle("GET", pattern, handler)
}

func (g *Gousagi) Post(pattern string, handler HandlerFunc) *Gousagi {
	return g.Handle("POST", pattern, handler)
}

func (g *Gousagi) Put(pattern string, handler HandlerFunc) *Gousagi {
	return g.Handle("Put", pattern, handler)
}

func (g *Gousagi) Delete(pattern string, handler HandlerFunc) *Gousagi {
	return g.Handle("DELETE", pattern, handler)
}

func (g *Gousagi) Patch(pattern string, handler HandlerFunc) *Gousagi {
	return g.Handle("PATCH", pattern, handler)
}

func (g *Gousagi) Options(pattern string, handler HandlerFunc) *Gousagi {
	return g.Handle("OPTIONS", pattern, handler)
}

func (g *Gousagi) Head(pattern string, handler HandlerFunc) *Gousagi {
	return g.Handle("HEAD", pattern, handler)
}

package gousagi

import (
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
)

type ResponseOptions struct {
	Status int
	Header http.Header
}

func (c *Context) Text(s string) {
	c.Writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	c.Writer.WriteHeader(http.StatusOK)
	c.Writer.Write([]byte(s))
}

func (c *Context) Json(args ...interface{}) {
	c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")

	status := http.StatusOK
	payload := M(args...)

	c.Writer.WriteHeader(status)
	if payload != nil {
		if err := json.NewEncoder(c.Writer).Encode(payload); err != nil {
			http.Error(c.Writer, err.Error(), http.StatusInternalServerError)
		}
	}
}

func (c *Context) Html(html string) {
	c.Writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	c.Writer.WriteHeader(http.StatusOK)
	c.Writer.Write([]byte(html))
}

func (c *Context) Bytes(b []byte) {
	c.Writer.Header().Set("Content-Type", "application/octet-stream")
	c.Writer.WriteHeader(http.StatusOK)
	c.Writer.Write(b)
}

func (c *Context) Stream(r io.Reader) error {
	c.Writer.Header().Set("Content-Type", "application/octet-stream")
	c.Writer.WriteHeader(http.StatusOK)
	_, err := io.Copy(c.Writer, r)
	return err
}

func (c *Context) File(path string) {
	http.ServeFile(c.Writer, c.Request, path)
}

func (c *Context) Download(path, name string) {
	if name == "" {
		name = filepath.Base(path)
	}
	c.Writer.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")
	http.ServeFile(c.Writer, c.Request, path)
}

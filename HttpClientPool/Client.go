package HttpClientPool

import (
	"net/http"
	"sync"
)

// HttpClientPool http客户端池
type HttpClientPool struct {
	pool sync.Pool
}

// Get a http.Client instance
func (h *HttpClientPool) Get() *http.Client {
	return h.pool.Get().(*http.Client)
}

// Put return a http.Client to pool
func (h *HttpClientPool) Put(c *http.Client) {
	h.pool.Put(c)
}

// NewHttpClientPool new http.client pool
func NewHttpClientPool(size int) *HttpClientPool {
	hcp := &HttpClientPool{pool: sync.Pool{
		New: func() any {
			return &http.Client{}
		},
	}}

	for i := 0; i < size; i++ {
		x := &http.Client{}
		hcp.Put(x)
	}

	return hcp
}

// NewHttpClientPoolWithTemplate new http.client pool by template
func NewHttpClientPoolWithTemplate(size int, template http.Client) *HttpClientPool {
	hcp := &HttpClientPool{pool: sync.Pool{
		New: func() any {
			return &http.Client{
				Transport:     template.Transport,
				CheckRedirect: template.CheckRedirect,
				Jar:           template.Jar,
				Timeout:       template.Timeout,
			}
		},
	}}

	for i := 0; i < size; i++ {
		x := &http.Client{
			Transport:     template.Transport,
			CheckRedirect: template.CheckRedirect,
			Jar:           template.Jar,
			Timeout:       template.Timeout,
		}
		hcp.Put(x)
	}

	return hcp
}

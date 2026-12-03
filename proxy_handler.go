package main

import (
	"net"
	"net/http"
	"strings"

	"github.com/contentsquare/chproxy/config"
)

const (
	xForwardedForHeader = "X-Forwarded-For"
	xRealIPHeader       = "X-Real-Ip"
	forwardedHeader     = "Forwarded"
)

type ProxyHandler struct {
	proxy *config.Proxy
}

func NewProxyHandler(proxy *config.Proxy) *ProxyHandler {
	return &ProxyHandler{
		proxy: proxy,
	}
}

// GetRemoteAddr returns the address of the client behind the proxies.
//
// Each proxy appends the address it got the request from, so the last address is the only
// one that the client could not write itself. The addresses are read from the last one,
// skipping the trusted proxies: the first other address is the client.
func (m *ProxyHandler) GetRemoteAddr(r *http.Request) string {
	if !m.proxy.Enable || !m.isFromProxy(r) {
		return r.RemoteAddr
	}

	addrs := m.forwardedAddrs(r)
	for i := len(addrs) - 1; i >= 0; i-- {
		addr := strings.TrimSpace(addrs[i])
		if !isValidAddr(addr) {
			break
		}
		if i == 0 || !m.isTrustedProxy(addr) {
			return addr
		}
	}

	return r.RemoteAddr
}

// isFromProxy tells whether the request comes from a proxy, whose headers can be trusted.
// Any client is taken for a proxy if no trusted proxies are configured.
func (m *ProxyHandler) isFromProxy(r *http.Request) bool {
	return len(m.proxy.TrustedProxies) == 0 || (isValidAddr(r.RemoteAddr) && m.proxy.TrustedProxies.Contains(r.RemoteAddr))
}

// isTrustedProxy needs a valid addr.
func (m *ProxyHandler) isTrustedProxy(addr string) bool {
	return len(m.proxy.TrustedProxies) > 0 && m.proxy.TrustedProxies.Contains(addr)
}

// isValidAddr checks if the Addr is a valid IP or IP:port.
func isValidAddr(addr string) bool {
	if addr == "" {
		return false
	}

	ip, _, err := net.SplitHostPort(addr)
	if err != nil {
		return net.ParseIP(addr) != nil
	}

	return net.ParseIP(ip) != nil
}

// forwardedAddrs returns the addresses of the proxy header, in the order the proxies added them.
func (m *ProxyHandler) forwardedAddrs(r *http.Request) []string {
	if m.proxy.Header != "" {
		return strings.Split(headerValue(r, m.proxy.Header), ",")
	}

	if fwd := headerValue(r, xForwardedForHeader); fwd != "" {
		return strings.Split(fwd, ",")
	}
	if fwd := headerValue(r, xRealIPHeader); fwd != "" {
		return strings.Split(fwd, ",")
	}
	// See: https://tools.ietf.org/html/rfc7239.
	return parseForwardedHeader(headerValue(r, forwardedHeader))
}

// headerValue joins the lines of a header: a proxy may add its own line instead of
// appending to the one sent by the client.
func headerValue(r *http.Request, name string) string {
	return strings.Join(r.Header.Values(name), ",")
}

// parseForwardedHeader returns the `for` addresses of a Forwarded header.
func parseForwardedHeader(fwd string) []string {
	var addrs []string
	for _, element := range strings.Split(fwd, ",") {
		for _, pair := range strings.Split(element, ";") {
			pair = strings.TrimSpace(pair)
			if len(pair) > 4 && strings.EqualFold(pair[:4], "for=") {
				trimmedAddr := strings.
					NewReplacer("\"", "", "[", "", "]", "").
					Replace(pair[4:]) // If IpV6, remove brackets and quotes.
				addrs = append(addrs, trimmedAddr)
			}
		}
	}

	return addrs
}

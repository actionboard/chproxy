---
title: Network Proxy
sidebar:
    order: 7
---

By default, `Chproxy` extracts the HTTP requests remote address. `Chproxy` can be configured to run behind another network proxy as well, by including the following configuration:

```yml
server:
  proxy:
    enable: true
```

When `Chproxy` is run with proxy mode enabled, `Chproxy` will try to parse the following headers to extract the remote address:

- `X-Forwarded-For`
- `X-Real-IP`
- `Forwarded`

Each proxy appends the address it received the request from, so the last address is the only one that the client could not write itself. `Chproxy` takes the last address as the remote address. For example in the case where `X-Forwarded-For: 10.0.0.1, 10.3.2.1`, `Chproxy` assumes `10.3.2.1` is the correct address.

If there are several proxies in front of `Chproxy`, or if clients can also connect to `Chproxy` directly, list the proxies:

```yml
server:
  proxy:
    enable: true
    trusted_proxies: ["10.3.0.0/16"]
```

Each item may contain an IP, an IP subnet mask or the name of a network group. The headers are parsed only if the request comes from a trusted proxy, and the remote address is the last address that is not a trusted proxy. For example in the case where `X-Forwarded-For: 10.0.0.1, 192.0.2.7, 10.3.2.1`, `Chproxy` assumes `192.0.2.7` is the correct address.

`Chproxy` reads the first of the three headers that is set. If your proxy sets only `X-Real-IP` or `Forwarded`, make sure it removes the `X-Forwarded-For` sent by the client, or select the header it sets with the `header` option below.

Without `trusted_proxies`, any client that can connect to `Chproxy` directly is taken for a proxy and may send the address of its choice, which defeats `allowed_networks`.

If you have a custom header that contains the real remote address, it is possible to configure `Chproxy` to parse that header instead of the common proxy headers:

```yml
server:
  proxy:
    enable: true
    header: X-MyCustomHeader
```

The header is read the same way: it contains either the remote address or a list of addresses. Make sure that your proxy sets this header itself instead of passing the one sent by the client.

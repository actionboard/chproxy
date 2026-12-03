FROM debian:13-slim

RUN apt-get update && \
    apt-get upgrade -y && \
    apt-get install -y --no-install-recommends ca-certificates curl && \
    rm -rf /var/lib/apt/lists/*

COPY chproxy /

EXPOSE 9090

# An unprivileged user: the mounted config and certificates must be readable by it,
# and the cache and autocert directories writable.
USER 65532:65532

ENTRYPOINT ["/chproxy"]
CMD [ "--help" ]

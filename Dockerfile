FROM alpine:latest

RUN apk add --no-cache just \
    && wget -qO- "https://go.dev/dl/$(wget -qO- 'https://go.dev/VERSION?m=text' | head -n 1).linux-amd64.tar.gz" \
    | tar -xz -C /usr/local \
    && adduser -D pruebas

USER pruebas

ENV PATH=/usr/local/go/bin:$PATH GOCACHE=/tmp/cache

WORKDIR /app/test

ENTRYPOINT ["just", "test"]
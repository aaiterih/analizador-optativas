FROM alpine:latest

RUN apk add --no-cache just \
    && adduser -D pruebas \
    && mkdir /opt/go \
    && chown pruebas /opt/go

USER pruebas

RUN wget -qO- "https://go.dev/dl/$(wget -qO- 'https://go.dev/VERSION?m=text' | head -n 1).linux-amd64.tar.gz" \
    | tar -xz -C /opt/go --strip-components=1

ENV PATH=/opt/go/bin:$PATH GOCACHE=/tmp/cache

WORKDIR /app/test

ENTRYPOINT ["just", "test"]
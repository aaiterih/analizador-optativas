FROM alpine:latest

RUN apk add --no-cache just \
    && adduser -D pruebas

USER pruebas

RUN wget -qO- "https://go.dev/dl/$(wget -qO- 'https://go.dev/VERSION?m=text' | head -n 1).linux-amd64.tar.gz" \
    | tar -xz -C /home/pruebas

ENV PATH=/home/pruebas/go/bin:$PATH GOCACHE=/tmp/cache

WORKDIR /app/test

ENTRYPOINT ["just", "test"]

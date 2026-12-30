FROM debian:stable-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends just curl ca-certificates \
    && curl -sSfL "https://go.dev/dl/$(curl -sSf 'https://go.dev/VERSION?m=text' | head -n 1).linux-amd64.tar.gz" \
    | tar -xz -C /usr/local \
    && apt-get purge -y --autoremove curl ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && useradd pruebas

USER pruebas

ENV PATH=/usr/local/go/bin:$PATH GOCACHE=/tmp/cache

WORKDIR /app/test

ENTRYPOINT ["just", "test"]
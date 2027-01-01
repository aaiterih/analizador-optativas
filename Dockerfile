FROM photon:latest

RUN mkdir -p /opt/pruebas \
    && chown nobody /opt/pruebas

USER nobody

RUN curl -sSfL "https://go.dev/dl/$(curl -sSf 'https://go.dev/VERSION?m=text' | head -n 1).linux-amd64.tar.gz" \
    | tar -xz -C /opt/pruebas

ENV PATH=/opt/pruebas/go/bin:$PATH

RUN curl -sSf https://just.systems/install.sh | bash -s -- --to /opt/pruebas/bin

ENV PATH=/opt/pruebas/bin:$PATH GOCACHE=/tmp/cache

ENV GOMODCACHE=/opt/pruebas/mod

COPY --chown=nobody go.mod go.sum justfile /opt/pruebas/proyecto/

RUN just --justfile /opt/pruebas/proyecto/justfile install \
    && rm -r /opt/pruebas/proyecto

WORKDIR /app/test

ENTRYPOINT ["just", "test"]

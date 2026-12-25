FROM openeuler/go:latest

RUN dnf install -y --repo OS shadow \
    && dnf clean all \
    && useradd pruebas \
    && curl --proto '=https' --tlsv1.2 -sSf https://just.systems/install.sh \
    | bash -s -- --to /usr/local/bin

USER pruebas

ENV GOCACHE=/tmp/cache

WORKDIR /app/test

ENTRYPOINT ["just", "test"]

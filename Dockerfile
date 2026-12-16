FROM bitnami/golang:latest

RUN curl --proto '=https' --tlsv1.2 -sSf https://just.systems/install.sh \
    | bash -s -- --to /usr/local/bin \
    && useradd pruebas

USER pruebas

ENV GOCACHE=/tmp/cache

WORKDIR /app/test

ENTRYPOINT ["just", "test"]
FROM golang:latest

RUN apt-get update \
    && apt-get install -y --no-install-recommends just \
    && rm -rf /var/lib/apt/lists/* \
    && useradd pruebas

USER pruebas

ENV GOCACHE=/tmp/cache

WORKDIR /app/test

ENTRYPOINT ["just", "test"]
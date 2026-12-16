FROM webhippie/golang:latest

RUN apk add --no-cache just \
    && adduser -D pruebas

USER pruebas

ENV GOCACHE=/tmp/cache

WORKDIR /app/test

ENTRYPOINT ["just", "test"]
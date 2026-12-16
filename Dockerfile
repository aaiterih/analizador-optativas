FROM photon:latest

RUN curl -sSfL "https://go.dev/dl/$(curl -sSf 'https://go.dev/VERSION?m=text' | head -n 1).linux-amd64.tar.gz" \
    | tar -xz -C /usr/local \
    && curl --proto '=https' --tlsv1.2 -sSf https://just.systems/install.sh \
    | bash -s -- --to /usr/local/bin \
    && tdnf install -y shadow \
    && useradd pruebas \
    && tdnf remove -y shadow \
    && tdnf clean all

USER pruebas

ENV PATH=/usr/local/go/bin:$PATH GOCACHE=/tmp/cache

WORKDIR /app/test

ENTRYPOINT ["just", "test"]
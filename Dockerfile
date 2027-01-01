FROM photon:latest

RUN mkdir -p /opt/pruebas \
    && chown nobody /opt/pruebas

USER nobody

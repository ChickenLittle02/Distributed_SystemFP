# Imagen de un nodo de la fase 2 (F2-R15): origen, borde o directorio.
# Un docker run arranca un solo proceso. No hay compose.
# El proceso escucha en 0.0.0.0 y el puerto de la configuración
# (P20_ESCUCHA), para que docker -p alcance el socket. Quien marca a
# otro nodo usa la IP literal de la configuración. La caché no resuelve nombres.
# El volumen se monta con -v. El cuerpo viaja como bytes.
# La imagen copia config.json (127.0.0.1) y config.docker.json
# (172.28.0.0/16). En la red p20 el docker run monta el de Docker
# o pasa -config fase2/config.docker.json. Receta: docs/fase2/codigo.md.

FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY fase2 ./fase2
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/origen ./fase2/cmd/origen \
 && CGO_ENABLED=0 GOOS=linux go build -o /out/borde ./fase2/cmd/borde \
 && CGO_ENABLED=0 GOOS=linux go build -o /out/directorio ./fase2/cmd/directorio

FROM alpine:3.20
RUN mkdir -p /app/contenido /app/logs /app/volumen /app/fase2
COPY --from=build /out/origen /out/borde /out/directorio /usr/local/bin/
COPY fase2/config.json fase2/config.docker.json /app/fase2/
COPY docker/entrada.sh /entrada.sh
RUN chmod +x /entrada.sh
WORKDIR /app
ENTRYPOINT ["/entrada.sh"]

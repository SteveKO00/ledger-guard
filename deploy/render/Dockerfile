FROM golang:1.26.12-bookworm@sha256:d82c8c8dab5c865232fec0667bc1d1e7796800739ec1cac0c9ba88dd744adeb0 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY cmd cmd
COPY internal internal
COPY web web
COPY deploy/render deploy/render
RUN CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /api ./cmd/api && CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /lg ./cmd/lg && CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /edge ./deploy/render

# The reference generator and its download tools belong in the build stage.
RUN apt-get update && apt-get install -y --no-install-recommends python3 python3-yaml curl && rm -rf /var/lib/apt/lists/*
COPY schemas schemas
RUN curl --fail --silent --show-error --retry 2 https://registry.npmjs.org/swagger-ui-dist/-/swagger-ui-dist-5.36.0.tgz -o /tmp/ui.tgz && python3 deploy/render/swagger_build.py /tmp/ui.tgz /reference && rm /tmp/ui.tgz

FROM postgres:17-bookworm@sha256:b05ed042e6779f57c6a9b67eb475035c254a7ac8b6dfb1280491aa5bd83da3b8
# Apply available distribution security updates. The inherited gosu binary
# is unnecessary: this image starts directly as postgres, never as root.
RUN apt-get update && apt-get upgrade -y && apt-get install -y --no-install-recommends python3 openssl ca-certificates && rm -f /usr/local/bin/gosu && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /api /edge /lg /app/
COPY --from=build /reference /app/reference
COPY migrations migrations
COPY scripts/pg.sh scripts/pg.sh
COPY deploy/render/run.sh deploy/render/boot.py ./
USER postgres
ENV PORT=10000
ENTRYPOINT ["python3","boot.py"]

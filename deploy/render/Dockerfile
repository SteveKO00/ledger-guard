FROM golang:1.26.12-bookworm@sha256:d82c8c8dab5c865232fec0667bc1d1e7796800739ec1cac0c9ba88dd744adeb0 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY cmd cmd
COPY internal internal
COPY web web
COPY deploy/render deploy/render
RUN CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /api ./cmd/api && CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /lg ./cmd/lg && CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /edge ./deploy/render

FROM postgres:17-bookworm
RUN apt-get update && apt-get install -y --no-install-recommends python3 openssl curl && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /api /edge /lg /app/
COPY migrations migrations
COPY scripts/pg.sh scripts/pg.sh
COPY deploy/render/run.sh run.sh
USER postgres
ENV PORT=10000
ENTRYPOINT ["bash","scripts/pg.sh","bash","run.sh"]

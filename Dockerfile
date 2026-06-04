ARG GO_IMAGE=docker.m.daocloud.io/library/golang:1.26.3-bookworm
ARG RUNTIME_IMAGE=docker.m.daocloud.io/library/debian:bookworm-slim

FROM ${GO_IMAGE} AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go env -w GOPROXY=https://goproxy.cn,direct && go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM ${RUNTIME_IMAGE}

WORKDIR /app

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/server /app/server
COPY data/uploads /app/data/uploads

EXPOSE 8080

ENTRYPOINT ["/app/server"]
CMD ["-addr", ":8080", "-data", "data/uploads", "-top-k", "3"]

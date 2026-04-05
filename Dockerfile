FROM golang:1.25.1 AS builder

ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_DATE=unknown

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build \
    -ldflags="-s -w -X go-im/internal/buildinfo.Version=${VERSION} -X go-im/internal/buildinfo.Commit=${COMMIT} -X go-im/internal/buildinfo.BuildDate=${BUILD_DATE}" \
    -o /out/go-im .

FROM gcr.io/distroless/base-debian12:nonroot

WORKDIR /app

COPY --from=builder /out/go-im /app/go-im

EXPOSE 8080

ENTRYPOINT ["/app/go-im"]

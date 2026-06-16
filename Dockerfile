FROM --platform=$BUILDPLATFORM golang:1.23-bookworm AS builder
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
ARG TARGETOS=linux
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/poster-splitter .

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /out/poster-splitter /app/poster-splitter
COPY --from=builder /src/static /app/static
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app/poster-splitter", "-addr", ":8080", "-static", "/app/static"]

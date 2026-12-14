# Multi-stage build shared by all AES services (ADR-007).
# Usage: docker build --build-arg SERVICE=<name> -f deploy/docker/Dockerfile .
FROM golang:1.26-alpine AS build
ARG SERVICE
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/service ./cmd/${SERVICE}

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/service /app/service
USER 65532:65532
EXPOSE 8080 9090
ENTRYPOINT ["/app/service"]

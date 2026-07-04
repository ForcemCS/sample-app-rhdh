# Build a static binary, then ship it on a minimal distroless base.
# Replaces the jib Maven profile from the original Spring Boot project.
FROM golang:1.24 AS build
WORKDIR /src

# Cache modules first for faster incremental builds.
COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/app .

FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/app /app
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app"]

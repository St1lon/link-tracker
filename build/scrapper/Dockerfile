FROM golang:1.25-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY pkg/ pkg/
RUN CGO_ENABLED=0 go build -mod=mod -o /scrapper ./cmd/scrapper/

FROM alpine:3.20
WORKDIR /app
COPY migrations /app/migrations
COPY --from=build /scrapper /app/scrapper
ENV MIGRATIONS_PATH=/app/migrations
ENTRYPOINT ["/app/scrapper"]

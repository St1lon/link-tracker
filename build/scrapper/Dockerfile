FROM golang:1.25-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
COPY vendor/ vendor/
COPY cmd/ cmd/
COPY internal/ internal/
COPY pkg/ pkg/
RUN CGO_ENABLED=0 go build -mod=vendor -o /scrapper ./cmd/scrapper/

FROM alpine:3.20
COPY --from=build /scrapper /scrapper
ENTRYPOINT ["/scrapper"]
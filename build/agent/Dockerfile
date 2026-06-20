FROM golang:1.25-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY pkg/ pkg/
RUN CGO_ENABLED=0 go build -mod=mod -o /agent ./cmd/agent/

FROM alpine:3.20
WORKDIR /app
COPY configs/ /app/configs/
COPY --from=build /agent /agent
ENTRYPOINT ["/agent"]

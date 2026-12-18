# syntax=docker/dockerfile:1

ARG GO_VERSION=latest
FROM golang:${GO_VERSION} AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY ./ ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api

FROM gcr.io/distroless/base-debian13 AS prod

WORKDIR /app

COPY --from=build /bin/api /app/api

ARG HTTP_PORT
EXPOSE ${HTTP_PORT}

USER nonroot:nonroot

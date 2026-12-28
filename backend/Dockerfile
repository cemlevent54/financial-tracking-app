# syntax=docker/dockerfile:1
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# timetzdata: saat dilimi verisi binary'ye gömülür (cron saatleri TZ'ye göredir).
RUN CGO_ENABLED=0 go build -trimpath -tags timetzdata -ldflags="-s -w" -o /out/ \
    ./cmd/api ./cmd/worker ./cmd/migrate ./cmd/seed

FROM alpine:3.22
ENV TZ=Europe/Istanbul
RUN adduser -D -H app
COPY --from=build /out/ /usr/local/bin/
USER app
EXPOSE 8080
CMD ["api"]

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /micam .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates ffmpeg tzdata
WORKDIR /data
COPY --from=build /micam /usr/local/bin/micam
EXPOSE 1984 8554 8555/tcp 8555/udp
CMD ["/usr/local/bin/micam"]

FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
ARG GIT_SHA=dev
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags="-s -w -X main.commit=${GIT_SHA} -X main.buildTime=$(date -u +%FT%TZ)" \
    -o /out/pingdeck ./cmd/pingdeck

FROM alpine:3.25.1
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 app
COPY --from=build /out/pingdeck /usr/local/bin/pingdeck
COPY NOTICE.txt /usr/share/doc/pingdeck/NOTICE.txt
USER 10001
EXPOSE 8080
CMD ["pingdeck"]

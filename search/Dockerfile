FROM golang:1.27-alpine AS build
WORKDIR /src
COPY search .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/polka ./cmd/quality

FROM alpine:3.25
RUN adduser -D -u 10001 app
COPY --from=build /out/ /usr/local/bin/
COPY data /data
USER app
CMD ["polka"]

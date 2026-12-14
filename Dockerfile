FROM golang:1.27-alpine AS build

WORKDIR /src
COPY go.mod ./
COPY src/go ./src/go
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/concurrency ./src/go

FROM alpine:3.22

RUN adduser -D -H appuser
COPY --from=build --chown=appuser:appuser /out/concurrency /usr/local/bin/concurrency
USER appuser
ENTRYPOINT ["concurrency"]
CMD ["all"]

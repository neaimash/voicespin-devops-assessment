FROM golang:1.27.5-alpine3.25 AS builder

WORKDIR /src

COPY src/go.mod ./

RUN go mod download

COPY src/*.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /call-events .

FROM scratch

COPY --from=builder --chmod=0555 /call-events /call-events

USER 10001:0

EXPOSE 8080

ENTRYPOINT ["/call-events"]
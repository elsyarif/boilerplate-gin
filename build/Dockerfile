FROM golang:1.25-alpine AS builder

RUN \
    apk add --no-cache bash git openssh && \
    apk --no-cache add curl && \
    apk --no-cache add vim && \
    apk --no-cache add busybox-extras

ADD ../ /app
RUN cd /app
WORKDIR /app/cmd/app/

RUN go mod download
RUN go build -o main .

FROM alpine:3.13 AS runner

WORKDIR /app/cmd/
COPY ../config.yml .

COPY --from=builder /app/cmd/app/main .

RUN apk add --no-cache tzdata
CMD ["/app/cmd/main"]
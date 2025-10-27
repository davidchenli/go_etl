FROM golang:1.25.0-alpine as builder

ARG CGO_ENABLED=0
ARG INSTALL_BIND_TOOLS=0

WORKDIR /app

# CGO_ENABLED=1 時 安裝 gcc / musl-dev
RUN if [ "$CGO_ENABLED" = "1" ]; then \
        apk add --no-cache gcc musl-dev; \
    fi


COPY go.mod ./
RUN go mod download

COPY . .
RUN GOOS=linux \
    CGO_ENABLED=${CGO_ENABLED} \
    go build -o /out/test main.go


FROM alpine:3.19 as runtime


RUN if [ "${INSTALL_BIND_TOOLS}" = "1" ]; then apk update && apk add --no-cache bind-tools; fi

COPY --from=builder /out/test /usr/local/bin/test

ENV PATH=/usr/local/bin:$PATH
WORKDIR /work

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/test"]
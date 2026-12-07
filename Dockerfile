FROM golang:1 AS build

ENV CGO_ENABLED=0

RUN update-ca-certificates

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build ./... && go build -o later-list


FROM scratch

ENV TELEGRAM_BOT_KEY=''

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

WORKDIR /app

COPY --from=build --chown=1001 /build/later-list ./later-list

USER 1001

ENTRYPOINT ["/app/later-list"]

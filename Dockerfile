FROM golang:alpine3.22 as builder

WORKDIR /app

# pre-copy/cache go.mod for pre-downloading dependencies and only redownloading them in subsequent builds if they change
COPY go.mod ./
RUN go mod download

COPY *.go ./
COPY lti/ lti/
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o evalsys .

FROM scratch

WORKDIR /app

COPY --from=builder /app/evalsys .

EXPOSE 8080

CMD ["./evalsys"]

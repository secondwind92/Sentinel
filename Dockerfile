FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod *.go ./
RUN go mod download github.com/lib/pq
RUN CGO_ENABLED=0 go build -o /sentinel .
FROM alpine:3.21
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /sentinel /usr/local/bin/sentinel
COPY web ./web
CMD ["sentinel"]

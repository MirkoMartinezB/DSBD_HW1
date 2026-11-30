FROM golang:1.26-alpine AS build

WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/identity ./cmd/identity

FROM alpine:3.22
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=build /out/identity /app/identity
EXPOSE 8080
ENTRYPOINT ["/app/identity"]

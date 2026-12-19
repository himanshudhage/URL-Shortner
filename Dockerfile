FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -o /urlshortener .

FROM alpine:3.20
COPY --from=build /urlshortener /urlshortener
EXPOSE 8080
CMD ["/urlshortener"]

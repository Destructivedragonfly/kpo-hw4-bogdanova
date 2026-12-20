FROM golang:1.24-alpine AS build
WORKDIR /src
COPY . .
ARG SERVICE
RUN go mod tidy && CGO_ENABLED=0 go build -o /app ./cmd/${SERVICE}

FROM alpine:3.20
COPY --from=build /app /app
ENTRYPOINT ["/app"]

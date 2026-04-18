FROM golang:1.22-alpine AS build
WORKDIR /src
COPY testapp/go.mod testapp/main.go ./
RUN go build -o /server main.go

FROM alpine:3.19
COPY --from=build /server /server
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/server"]

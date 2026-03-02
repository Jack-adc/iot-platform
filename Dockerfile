FROM golang:1.20-bullseye AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/iot-server ./cmd/server

FROM gcr.io/distroless/base-debian11
COPY --from=build /bin/iot-server /bin/iot-server
EXPOSE 8080
ENTRYPOINT ["/bin/iot-server"]

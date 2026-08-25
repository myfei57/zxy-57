FROM golang:1.23-bookworm AS build
WORKDIR /src
ENV GOPROXY=off GOSUMDB=off
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal
RUN go build -mod=vendor -o /out/elevgroup ./cmd/elevgroup

FROM golang:1.23-bookworm
WORKDIR /app
COPY --from=build /out/elevgroup /app/elevgroup
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal
ENV GOPROXY=off GOSUMDB=off
EXPOSE 8080
CMD ["/app/elevgroup", "-addr", ":8080", "-data", "/app/data"]

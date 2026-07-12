FROM golang:1.22 AS build
WORKDIR /app
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o rt-analytics .

FROM gcr.io/distroless/static-debian12
COPY --from=build /app/rt-analytics /rt-analytics
EXPOSE 8080
ENTRYPOINT ["/rt-analytics"]

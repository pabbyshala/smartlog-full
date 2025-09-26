FROM golang:1.22 AS builder
WORKDIR /src
COPY go.mod .
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/smartlog-backend ./

FROM gcr.io/distroless/static:nonroot
COPY --from=builder /bin/smartlog-backend /app/smartlog-backend
COPY migrate.sql /app/migrate.sql
WORKDIR /app
USER nonroot:nonroot
ENV JWT_SECRET=dev-secret-change-me
ENTRYPOINT ["/app/smartlog-backend"]
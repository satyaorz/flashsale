FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/flashsale ./cmd/flashsale

FROM alpine:3.24
WORKDIR /work
RUN chown 65532:65532 /work
COPY --from=builder /out/flashsale /usr/local/bin/flashsale
USER 65532:65532
EXPOSE 8088
ENTRYPOINT ["flashsale"]
CMD ["serve", "-addr", "0.0.0.0:8088", "-migrate"]

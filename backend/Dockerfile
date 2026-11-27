FROM golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY docs/ ./docs/
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/wishlist ./cmd/app

FROM scratch

COPY --from=builder /out/wishlist /wishlist
USER 65532:65532
EXPOSE 8080

ENTRYPOINT ["/wishlist"]

# One image holds every service. Compose and the cloud choose which to run.

FROM golang:1.27-alpine AS build
WORKDIR /src
# Dependencies first: this layer is rebuilt only when go.mod or go.sum change.
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
# CGO off gives static binaries. -trimpath removes local paths from them.
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/ ./cmd/...

FROM alpine:3
RUN adduser -D -u 10001 flowforge
COPY --from=build /out/ /usr/local/bin/
# Never run as root.
USER 10001
CMD ["flowforge-server"]

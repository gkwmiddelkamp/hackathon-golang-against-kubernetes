FROM golang:1.26 as build

WORKDIR /src
COPY go.mod go.mod
COPY go.sum go.sum
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} go build -gcflags="all=-N -l" -ldflags "-X k8s.io/component-base/version.gitVersion=v0.0.0-development" -o /manager cmd/main.go


FROM alpine:3 as run
COPY --from=build /manager /manager
ENTRYPOINT ["/manager"]
USER 10001
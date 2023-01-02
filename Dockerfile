FROM golang:1.18 as gobuild
ARG VERSION=latest

WORKDIR /go/src/github.com/sachinms27/go-dig/go-dig-frontend-svc
ADD . ./

ENV GOPRIVATE "github.com/sachinms27/go-dig-lookup-svc"

RUN CGO_ENABLED=0 GOOS=linux GO111MODULE=on go build -mod=vendor -o go-dig-frontend-svc -ldflags "-X main.version=$VERSION" main.go

FROM gcr.io/distroless/base

COPY --from=gobuild /go/src/github.com/sachinms27/go-dig/go-dig-frontend-svc /bin
COPY ./docs /bin
COPY ./settings.json /bin

ENTRYPOINT ["/bin/go-dig-frontend-svc"]

FROM golang:1.25.1-alpine AS builder

RUN apk add --no-cache protoc protobuf-dev
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
ENV PATH="$PATH:$(go env GOPATH)/bin"


WORKDIR /app
COPY ./menu-service/go.mod ./menu-service/go.sum ./
RUN go mod download
COPY ./menu-service/ .
COPY ./proto/menu-service.proto .
RUN protoc --go_out=. --go-grpc_out=. ./menu-service.proto
WORKDIR /app/cmd/app
RUN GOOS=linux go build -o /app/main .


FROM alpine:latest
WORKDIR /
COPY --from=builder /app/main .
COPY ./menu-service/config.yml .

CMD ["./main"]
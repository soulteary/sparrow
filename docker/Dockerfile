FROM golang:1.27.5@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a AS Builder
ENV TZ=Asia/Shanghai
WORKDIR /app
ENV GO111MODULE=on
ENV CGO_ENABLED=0
COPY ./pkg ./pkg
COPY go.mod .
COPY go.sum .
RUN go mod download
COPY . .
RUN go build .


FROM debian:trixie@sha256:db311a288aef4e4e0a3c2c1de9a948150774c7a16ac449fc117c899faff8902c
RUN apt-get update && apt-get install -y ca-certificates
COPY --from=Builder /app/sparrow /bin/sparrow
ENV TZ=Asia/Shanghai
RUN cp /usr/share/zoneinfo/$TZ /etc/localtime && echo $TZ > /etc/timezone
EXPOSE 8080
CMD ["sparrow"]

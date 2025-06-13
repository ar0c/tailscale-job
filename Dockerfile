ARG RELEASE
FROM golang:1.23 AS builder
ARG RELEASE

RUN echo "Building with RELEASE=${RELEASE}"
WORKDIR /app
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ${RELEASE} .

FROM alpine:3.19
ARG RELEASE
ENV RELEASE=${RELEASE}

WORKDIR /app
COPY --from=builder /app/${RELEASE} .
EXPOSE 8080
CMD ["sh", "-c", "./${RELEASE}"]

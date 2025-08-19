# Minimal multi-stage Dockerfile that uses the repository Makefile to build
# Build stage: install build tools and run `make build GOOS=linux GOARCH=amd64`
FROM golang:1.24-alpine AS build
# Install bash because the repository Makefile sets SHELL := /bin/bash
# also install build tools and git
RUN apk add --no-cache bash make git build-base
WORKDIR /src
COPY . .
# Ensure Go builds a static linux binary
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64
# Use the repository Makefile so repository build rules are respected
# Use `make build` in the image build stage (don't run the server during build)
RUN make build

# Final image: tiny runtime with compiled binary and public assets
FROM scratch
COPY --from=build /src/bin/linux/server /server
COPY --from=build /src/public /public
EXPOSE 8080
ENTRYPOINT ["/server"]
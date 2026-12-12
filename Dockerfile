# strata-cloud: the hosted API. The CLI is built with `make build` instead.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/strata-cloud ./cmd/strata-cloud

FROM alpine:3.22
# git clones repositories; ca-certificates for HTTPS to GitHub and Neon.
RUN apk add --no-cache git ca-certificates && adduser -D -u 10001 strata
USER strata
ENV WORK_DIR=/tmp/strata-cloud PORT=8080
COPY --from=build /out/strata-cloud /usr/local/bin/strata-cloud
EXPOSE 8080
ENTRYPOINT ["strata-cloud"]

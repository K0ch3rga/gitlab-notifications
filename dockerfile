ARG GO_VERSION=1.25.2

FROM --platform=$BUILDPLATFORM golang:${GO_VERSION} AS build
WORKDIR /app
COPY go.mod go.sum .
RUN go mod download -x
RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=bind,source=go.sum,target=go.sum \
    --mount=type=bind,source=go.mod,target=go.mod \
    go mod download -x
ARG TARGETARCH
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /bin/glnot ./cmd
# RUN --mount=type=cache,target=/go/pkg/mod/ \
#     --mount=type=bind,target=. \
#     CGO_ENABLED=0 GOARCH=$TARGETARCH go build -v -o /bin/glnot .

FROM alpine:latest AS final
RUN --mount=type=cache,target=/var/cache/apk \
    apk --update add \
        ca-certificates \
        tzdata \
        && \
        update-ca-certificates
ARG UID=10001
RUN adduser \
    --disabled-password \
    --gecos "" \
    --home "/nonexistent" \
    --shell "/sbin/nologin" \
    --no-create-home \
    --uid "${UID}" \
    appuser
USER appuser
RUN ls
COPY --from=build /bin/glnot /bin/
EXPOSE 8080
ENTRYPOINT ["glnot", "start"]

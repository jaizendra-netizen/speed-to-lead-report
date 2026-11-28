FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /speedtolead ./cmd/speed-to-lead-report

FROM scratch
LABEL org.opencontainers.image.source="https://github.com/jaizendra-netizen/speed-to-lead-report" \
      org.opencontainers.image.url="https://www.onegtmlab.dev/glossary/speed-to-lead" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.title="speed-to-lead-report" \
      org.opencontainers.image.vendor="OneGTMLab"
COPY --from=build /speedtolead /speedtolead
ENTRYPOINT ["/speedtolead"]

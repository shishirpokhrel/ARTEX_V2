# syntax=docker/dockerfile:1
#
# Runtime image (do not build inside the image): only install common tools and copy the **pre-compiled Linux single binary**.
# Binaries are cross-compiled by the CI `binaries` job (pure Go, no QEMU) and placed in
# the build context at dist/<TARGETARCH>/artex. That way multi-arch builds on arm64 only emulate the apt layer,
# instead of emulating Next.js/Go compilation, which is much faster.
#
# When building the image locally by hand, prepare the binary first:
#   cd web && npm run build:static && cd ..
#   cp -r web/out server/webui/dist
#   CGO_ENABLED=0 GOARCH=amd64 go build -tags embedui -o dist/amd64/artex ./cmd/artex
#   docker build -t artex:local .
FROM python:3.12-slim-bookworm
ARG TARGETARCH
# Common tools: ripgrep / curl / vim, plus standard recon utilities (add/remove as needed).
# Install Node 20.x from NodeSource: bookworm's default apt nodejs is 18, and Playwright requires >=20.
RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates ripgrep curl wget vim git jq unzip \
      dnsutils iputils-ping netcat-openbsd inetutils-telnet whois nmap \
    && curl -fsSL https://deb.nodesource.com/setup_20.x | bash - \
    && apt-get install -y --no-install-recommends nodejs \
    && rm -rf /var/lib/apt/lists/*
# Pre-install Playwright MCP and CLI globally so npx doesn't download them over the network at runtime.
# @playwright/mcp: browser MCP runs `npx @playwright/mcp` directly (globally installed, no -y/@latest needed).
# @playwright/cli: provides playwright-cli, and `--help` verifies it is executable right after install.
# Also install playwright (for browser management) with `--with-deps` to pre-install Chromium and its system deps,
# so MCP/CLI work immediately on first container startup without downloading a browser online.
RUN npm install -g @playwright/mcp@latest @playwright/cli@latest playwright@latest \
    && playwright-cli --help \
    && playwright install --with-deps chromium \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
# Pre-compiled binary for the target architecture (dist/amd64/artex or dist/arm64/artex)
COPY dist/${TARGETARCH}/artex /app/artex
# Supervisor entrypoint script: decides whether to restart based on exit code after process exit; web UI one-click update relies on it to swap binaries.
# It also forwards SIGTERM to artex -- `docker stop` only sends the signal to PID 1;
# without forwarding, artex won't receive it for graceful shutdown and will be hard-killed with SIGKILL after 10s.
COPY start.sh /app/start.sh
RUN chmod +x /app/artex /app/start.sh
COPY skills/ /app/skills/
# Persistence mount point for data/ (SQLite + jwt.key)
VOLUME ["/app/data"]
EXPOSE 8787 8788
ENTRYPOINT ["/app/start.sh"]
CMD ["-addr", ":8787", "-proxy", ":8788"]

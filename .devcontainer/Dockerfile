FROM mcr.microsoft.com/devcontainers/base:ubuntu26.04

ARG TARGETARCH
ARG MISE_VERSION=v2026.12.7

RUN apt-get update \
    && apt-get install -y --no-install-recommends build-essential ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*

RUN set -eux; \
    case "${TARGETARCH}" in \
        amd64) mise_arch=x64; mise_sha256=a2d323c21b4e5386fe556aef130f2268620ad0a2fc4c7aff664e4275868a749f ;; \
        arm64) mise_arch=arm64; mise_sha256=98442d0a565fbd25a8e1393e9a830c8f118215210713065668109bada9e507a4 ;; \
        *) echo "Unsupported architecture: ${TARGETARCH}" >&2; exit 1 ;; \
    esac; \
    curl --fail --location --silent --show-error \
        "https://github.com/jdx/mise/releases/download/${MISE_VERSION}/mise-${MISE_VERSION}-linux-${mise_arch}.tar.gz" \
        --output /tmp/mise.tar.gz; \
    echo "${mise_sha256}  /tmp/mise.tar.gz" | sha256sum --check --status; \
    tar --extract --gzip --file=/tmp/mise.tar.gz --directory=/tmp; \
    install -m 0755 /tmp/mise/bin/mise /usr/local/bin/mise; \
    rm -rf /tmp/mise /tmp/mise.tar.gz

RUN printf '\neval "$(mise activate bash)"\n' >> /home/vscode/.bashrc \
    && chown vscode:vscode /home/vscode/.bashrc

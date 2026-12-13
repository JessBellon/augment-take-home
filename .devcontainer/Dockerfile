FROM mcr.microsoft.com/devcontainers/base:ubuntu26.04

ARG TARGETARCH
ARG MISE_VERSION=v2026.12.7

RUN apt-get update \
    && apt-get install -y --no-install-recommends build-essential ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*

RUN set -eux; \
    case "${TARGETARCH}" in \
        amd64) go_arch=amd64; go_sha256=174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91 ;; \
        arm64) go_arch=arm64; go_sha256=6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb ;; \
        *) echo "Unsupported architecture: ${TARGETARCH}" >&2; exit 1 ;; \
    esac; \
    install -d /usr/local/src; \
    curl --fail --location --silent --show-error \
        "https://dl.google.com/go/go1.27.5.linux-${go_arch}.tar.gz" \
        --output /usr/local/src/go.tar.gz; \
    echo "${go_sha256}  /usr/local/src/go.tar.gz" | sha256sum --check --status; \
    tar --extract --gzip --file=/usr/local/src/go.tar.gz --directory=/usr/local; \
    rm /usr/local/src/go.tar.gz

ENV PATH="/usr/local/go/bin:${PATH}"

RUN set -eux; \
    case "${TARGETARCH}" in \
        amd64) mise_arch=x64; mise_sha256=a2d323c21b4e5386fe556aef130f2268620ad0a2fc4c7aff664e4275868a749f ;; \
        arm64) mise_arch=arm64; mise_sha256=98442d0a565fbd25a8e1393e9a830c8f118215210713065668109bada9e507a4 ;; \
        *) echo "Unsupported architecture: ${TARGETARCH}" >&2; exit 1 ;; \
    esac; \
    curl --fail --location --silent --show-error \
        "https://github.com/jdx/mise/releases/download/${MISE_VERSION}/mise-${MISE_VERSION}-linux-${mise_arch}.tar.gz" \
        --output /usr/local/src/mise.tar.gz; \
    echo "${mise_sha256}  /usr/local/src/mise.tar.gz" | sha256sum --check --status; \
    mkdir /usr/local/src/mise; \
    tar --extract --gzip --file=/usr/local/src/mise.tar.gz --directory=/usr/local/src/mise; \
    install -m 0755 /usr/local/src/mise/bin/mise /usr/local/bin/mise; \
    rm -rf /usr/local/src/mise /usr/local/src/mise.tar.gz

RUN printf '\neval "$(mise activate bash)"\n' >> /home/vscode/.bashrc \
    && chown vscode:vscode /home/vscode/.bashrc

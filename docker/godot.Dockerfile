# syntax=docker/dockerfile:1
# Godot headless for code generation, client tests and exports (web / desktop).
# Only release(+android debug) templates are kept, so the image is ~1/3 of the full template set.

ARG DEBIAN_IMAGE=debian:trixie-slim

FROM ${DEBIAN_IMAGE} AS downloader
ARG GODOT_VERSION=4.7.2
ARG GODOT_RELEASE=stable
ARG TARGETARCH
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl unzip \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /dl
RUN set -eux; \
    base="https://github.com/godotengine/godot/releases/download/${GODOT_VERSION}-${GODOT_RELEASE}"; \
    case "${TARGETARCH}" in arm64) arch=arm64 ;; amd64) arch=x86_64 ;; *) echo "unsupported arch ${TARGETARCH}"; exit 1 ;; esac; \
    bin="Godot_v${GODOT_VERSION}-${GODOT_RELEASE}_linux.${arch}"; \
    tpl="Godot_v${GODOT_VERSION}-${GODOT_RELEASE}_export_templates.tpz"; \
    curl -fsSLO "${base}/SHA512-SUMS.txt"; \
    curl -fsSLO "${base}/${bin}.zip"; \
    curl -fsSLO "${base}/${tpl}"; \
    grep -E " (${bin}.zip|${tpl})$" SHA512-SUMS.txt | sha512sum -c -; \
    unzip -q "${bin}.zip" && mv "${bin}" godot; \
    mkdir -p templates; \
    unzip -q -j "${tpl}" \
      templates/version.txt \
      templates/web_nothreads_release.zip \
      templates/linux_release.x86_64 \
      templates/linux_release.arm64 \
      templates/windows_release_x86_64.exe \
      templates/macos.zip \
      templates/android_release.apk \
      templates/android_debug.apk \
      -d templates; \
    rm -f "${tpl}" "${bin}.zip"

FROM ${DEBIAN_IMAGE}
ARG GODOT_VERSION=4.7.2
ARG GODOT_RELEASE=stable
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates fontconfig \
    && rm -rf /var/lib/apt/lists/*
COPY --from=downloader /dl/godot /usr/local/bin/godot
COPY --from=downloader /dl/templates/ /root/.local/share/godot/export_templates/${GODOT_VERSION}.${GODOT_RELEASE}/
WORKDIR /src/app
ENTRYPOINT ["godot", "--headless"]

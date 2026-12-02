# syntax=docker/dockerfile:1
# Android export image: Godot headless + Temurin JDK 17 + Android SDK build-tools (apksigner).
# Building it accepts the Android SDK license, so the build refuses to run unless
# ACCEPT_ANDROID_SDK_LICENSES=yes is passed explicitly (see docs/development.md).

FROM kirito/godot:4.7.2
ARG ACCEPT_ANDROID_SDK_LICENSES=no
ARG JDK_URL=https://github.com/adoptium/temurin17-binaries/releases/download/jdk-17.0.21.1%2B2/OpenJDK17U-jdk_aarch64_linux_hotspot_17.0.21.1_2.tar.gz
ARG CMDLINE_TOOLS=commandlinetools-linux-16111833_latest.zip
ARG BUILD_TOOLS=35.0.1

RUN if [ "${ACCEPT_ANDROID_SDK_LICENSES}" != "yes" ]; then \
      echo "Refusing to build: review the Android SDK license and set ACCEPT_ANDROID_SDK_LICENSES=yes"; exit 1; fi

ENV JAVA_HOME=/opt/jdk \
    ANDROID_HOME=/opt/android-sdk \
    GODOT_ANDROID_KEYSTORE_DEBUG_PATH=/keystore/debug.keystore \
    GODOT_ANDROID_KEYSTORE_DEBUG_USER=androiddebugkey \
    GODOT_ANDROID_KEYSTORE_DEBUG_PASSWORD=android
ENV PATH=${JAVA_HOME}/bin:${ANDROID_HOME}/cmdline-tools/latest/bin:${PATH}

RUN apt-get update && apt-get install -y --no-install-recommends curl unzip \
    && rm -rf /var/lib/apt/lists/* \
    && mkdir -p ${JAVA_HOME} ${ANDROID_HOME}/cmdline-tools \
    && curl -fsSL "${JDK_URL}" | tar xz -C ${JAVA_HOME} --strip-components=1 \
    && curl -fsSLo /tmp/tools.zip "https://dl.google.com/android/repository/${CMDLINE_TOOLS}" \
    && unzip -q /tmp/tools.zip -d ${ANDROID_HOME}/cmdline-tools \
    && mv ${ANDROID_HOME}/cmdline-tools/cmdline-tools ${ANDROID_HOME}/cmdline-tools/latest \
    && rm /tmp/tools.zip \
    && yes | sdkmanager --licenses >/dev/null \
    && sdkmanager --install "build-tools;${BUILD_TOOLS}" "platforms;android-35" >/dev/null \
    && rm -rf /root/.android/cache

# Generates the (well-known, non-secret) debug keystore into the volume on first use.
RUN printf '%s\n' '#!/bin/sh' 'set -e' \
      'if [ ! -f "$GODOT_ANDROID_KEYSTORE_DEBUG_PATH" ]; then' \
      '  keytool -genkeypair -v -keystore "$GODOT_ANDROID_KEYSTORE_DEBUG_PATH" -storepass android -keypass android \' \
      '    -alias androiddebugkey -keyalg RSA -keysize 2048 -validity 10000 -dname "CN=Android Debug,O=Android,C=US" >/dev/null 2>&1' \
      'fi' \
      'exec godot --headless "$@"' > /usr/local/bin/godot-android && chmod +x /usr/local/bin/godot-android
ENTRYPOINT ["godot-android"]

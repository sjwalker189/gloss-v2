# gloss-fonts (../Dockerfile) with an X server (Xvfb), input (xdotool),
# the clipboard (xclip) and screenshots (ImageMagick's import).
ARG ARCH=arm64
FROM gloss-fonts:${ARCH}
RUN apt-get update && apt-get install -y --no-install-recommends xvfb xdotool xclip imagemagick && rm -rf /var/lib/apt/lists/*

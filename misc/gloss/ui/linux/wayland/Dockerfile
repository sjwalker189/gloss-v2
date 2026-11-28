# gloss-fonts (../Dockerfile) with a headless Wayland compositor (sway),
# a screenshot tool (grim) and a virtual keyboard (wtype).
ARG ARCH=arm64
FROM gloss-fonts:${ARCH}
RUN apt-get update && apt-get install -y --no-install-recommends sway grim wtype wl-clipboard && rm -rf /var/lib/apt/lists/*

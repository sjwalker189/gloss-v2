# gloss-fonts (../Dockerfile) with a headless Wayland compositor (sway),
# a screenshot tool (grim), a virtual keyboard (wtype), clipboard tools
# and Vulkan (Mesa's software driver, lavapipe).
ARG ARCH=arm64
FROM gloss-fonts:${ARCH}
RUN apt-get update && apt-get install -y --no-install-recommends sway grim wtype wl-clipboard libvulkan1 mesa-vulkan-drivers && rm -rf /var/lib/apt/lists/*

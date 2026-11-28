# gloss-fonts (../Dockerfile) with Vulkan: the loader, Mesa's software
# driver (lavapipe), glslang to compile the shaders, and vulkaninfo.
ARG ARCH=arm64
FROM gloss-fonts:${ARCH}
RUN apt-get update && apt-get install -y --no-install-recommends libvulkan1 mesa-vulkan-drivers glslang-tools vulkan-tools && rm -rf /var/lib/apt/lists/*

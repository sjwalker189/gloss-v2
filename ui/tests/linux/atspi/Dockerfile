# gloss-wayland (../wayland) with D-Bus, the accessibility bus and
# registry (at-spi2-core), and pyatspi to read the tree as a screen reader
# does; and an X server (Xvfb), to read it on X11 too.
ARG ARCH=arm64
FROM gloss-wayland:${ARCH}
RUN apt-get update && apt-get install -y --no-install-recommends dbus at-spi2-core python3-pyatspi gir1.2-atspi-2.0 python3-gi xvfb xdotool && rm -rf /var/lib/apt/lists/*

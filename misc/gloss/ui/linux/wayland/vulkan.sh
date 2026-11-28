#!/bin/sh
# Inside the container: the test app drawn by Vulkan (lavapipe), its
# frames read back into wl_shm buffers: waits for its first frame.
GLOSS_GUI_DEBUG=1 /t/wlinput > /t/wlvk.log 2>&1 &
for i in $(seq 240); do grep -q "gui: frame" /t/wlvk.log && break; sleep 0.5; done
sleep 1
grim /t/wayland-vulkan.png
grep -o "Vulkan on [a-z]*" /t/wlvk.log | head -1
grep -c "gui: frame" /t/wlvk.log | sed 's/^[1-9][0-9]*$/framed/'

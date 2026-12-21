$ gloss run
$ gloss build -o hello . && ./hello && rm hello
$ GLOSS_OS=linux GLOSS_ARCH=arm64 gloss build -o hello-linux . && echo built && rm hello-linux
$ gloss list -f '{{.Name}} {{.GoFiles}}' .
$ GLOSS_OS=linux gloss list -f '{{.Name}} {{.GoFiles}}' .

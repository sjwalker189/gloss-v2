$ gloss run
$ gloss build -o hello . && ./hello && rm hello
$ GOOS=linux GOARCH=arm64 gloss build -o hello-linux . && echo built && rm hello-linux
$ gloss list -f '{{.Name}} {{.GoFiles}}' .
$ GOOS=linux gloss list -f '{{.Name}} {{.GoFiles}}' .

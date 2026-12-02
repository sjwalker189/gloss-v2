$ gloss run
$ gloss build -o hello . && ./hello && rm hello
$ GLOSSOS=linux GLOSSARCH=arm64 gloss build -o hello-linux . && echo built && rm hello-linux
$ gloss list -f '{{.Name}} {{.GoFiles}}' .
$ GLOSSOS=linux gloss list -f '{{.Name}} {{.GoFiles}}' .

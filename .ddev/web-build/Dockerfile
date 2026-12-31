# Go and the Laravel CLI, missing from the default DDEV image.
COPY --from=golang:1.27 /usr/local/go /usr/local/go
RUN ln -s /usr/local/go/bin/go /usr/local/go/bin/gofmt /usr/local/bin/
RUN curl -fsSL https://laravel.com/install.sh | LARAVEL_CLI_UNMANAGED_INSTALL=/usr/local/bin sh

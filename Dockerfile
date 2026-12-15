# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN GOOS=js GOARCH=wasm go build -tags mygo_noinspector -trimpath -ldflags="-s -w -X github.com/egoist/mygo.production=1" -o web/app.wasm ./cmd/app \
 && cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/wasm_exec.js
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/epassword .

FROM scratch
COPY --from=builder /out/epassword /epassword
ENV PORT=3000
EXPOSE 3000
ENTRYPOINT ["/epassword"]

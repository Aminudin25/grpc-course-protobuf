# grpc-course-protobuf

Project latihan Protocol Buffers (protobuf) & gRPC menggunakan Go.

> Catatan konsep dan proses belajar (kenapa tiap langkah diperlukan) ada di [PEMBELAJARAN.md](PEMBELAJARAN.md). README ini fokus ke cara instalasi & menjalankan project.

## Prasyarat

| Tool | Kegunaan | Cek terpasang |
|---|---|---|
| [Go](https://go.dev/dl/) 1.25+ | Bahasa & toolchain utama | `go version` |
| [protoc](https://github.com/protocolbuffers/protobuf/releases) | Compiler `.proto` | `protoc --version` |
| `protoc-gen-go` | Plugin generate struct Go dari `message` | `protoc-gen-go --version` |
| `protoc-gen-go-grpc` | Plugin generate client/server dari `service` | `protoc-gen-go-grpc --version` |

## Instalasi

1. **Install Go** dari [go.dev/dl](https://go.dev/dl/), lalu pastikan `go version` bisa dipanggil dari terminal.

2. **Install `protoc`** — download binary/installer dari [protobuf releases](https://github.com/protocolbuffers/protobuf/releases) sesuai OS, lalu pastikan `protoc` ada di `PATH`.

3. **Install plugin Go untuk protoc**:

   ```
   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
   ```

   Pastikan `$GOPATH/bin` (atau `$(go env GOPATH)\bin` di Windows) ada di `PATH`, karena hasil `go install` diletakkan di situ.

4. **Clone/masuk ke project ini**, lalu download dependency Go:

   ```
   go mod download
   ```

## Struktur Project

```
proto/                          ← source .proto (ditulis manual)
  chat/chat.proto
  user/user.proto
  ecommerce/product/product.proto
  ecommerce/order/order.proto
pb/                              ← hasil generate (JANGAN diedit manual)
  chat/chat.pb.go, chat_grpc.pb.go
  user/user.pb.go, user_grpc.pb.go
  ecommerce/product/product.pb.go
  ecommerce/order/order.pb.go
go.mod                           ← module: grpc-course-protobuf
PEMBELAJARAN.md                  ← catatan konsep & proses belajar
```

## Generate Kode Go dari `.proto`

Setiap kali file di `proto/` diubah (menambah/mengubah `message` atau `service`), generate ulang dengan:

```
protoc --go_out=./pb --go-grpc_out=./pb \
  --proto_path=./proto \
  --go_opt=paths=source_relative --go-grpc_opt=paths=source_relative \
  proto/chat/chat.proto proto/user/user.proto proto/ecommerce/product/product.proto proto/ecommerce/order/order.proto
```

Hasilnya masuk ke folder `pb/` mengikuti struktur folder `proto/` sumbernya.

## Build

```
go build ./...
```

## Status Pengembangan

Lihat bagian **Status Saat Ini** di [PEMBELAJARAN.md](PEMBELAJARAN.md#8-status-saat-ini) untuk progres implementasi server/client.

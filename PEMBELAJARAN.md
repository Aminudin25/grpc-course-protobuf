# Catatan Pembelajaran: Protobuf & gRPC

Catatan ini merangkum langkah-langkah yang sudah dilalui dalam belajar Protocol Buffers (protobuf) dan gRPC, dari nol sampai bisa generate kode Go.

## 1. Konsep Dasar

**Protobuf** dan **gRPC** adalah dua teknologi yang terpisah, bukan satu paket wajib:

- **Protobuf** = format serialisasi data (mirip JSON/XML tapi biner & lebih efisien) + bahasa untuk mendefinisikan struktur data lewat file `.proto`. Bisa dipakai sendiri tanpa gRPC (misal untuk simpan data ke file atau kirim lewat message queue).
- **gRPC** = framework RPC (Remote Procedure Call) yang memakai protobuf sebagai format data default-nya, untuk memanggil fungsi di komputer/server lain lewat jaringan.

Dalam satu file `.proto`, ada dua jenis definisi:

| Definisi   | Fungsi                                  | Di-generate oleh          |
|------------|------------------------------------------|----------------------------|
| `message`  | Struktur data                            | `protoc-gen-go`            |
| `service`  | Kumpulan RPC (pemanggilan fungsi jarak jauh) | `protoc-gen-go-grpc`   |

Kalau `.proto` cuma berisi `message` (tanpa `service`), cukup `protoc-gen-go`. Begitu ada `service` dengan `rpc` di dalamnya, wajib tambah `protoc-gen-go-grpc`.

## 2. Menulis File `.proto`

Contoh dari project ini: [chat/chat.proto](chat/chat.proto)

```proto
syntax = "proto3";

package chat;

// supaya bisa di generate ke bahasa Go, kita perlu menambahkan option go_package
option go_package = "grpc-course-protobuf/pb";

service ChatService {
    rpc SendMessage(stream ChatMessage) returns (ChatResponse);       // Client Streaming
    rpc ReceiveMessage(ReceiveMessageRequest) returns (stream ChatMessage); // Server Streaming
    rpc Chat(stream ChatMessage) returns (stream ChatMessage);        // Bidirectional Streaming
}

message ChatMessage {
    int64 user_id = 1;
    string content = 2;
}

message ChatResponse {
    string message = 1;
}

message ReceiveMessageRequest {
    int64 user_id = 1;
}
```

Poin penting:
- `syntax = "proto3"` menentukan versi bahasa protobuf yang dipakai.
- `package` mencegah bentrok nama antar file `.proto` lain (namespace di level proto).
- `option go_package = "grpc-course-protobuf/pb";` **wajib** ditambahkan supaya `protoc-gen-go`/`protoc-gen-go-grpc` tahu path Go module tujuan hasil generate — tanpa ini, generator akan error atau tidak tahu ke mana kode Go harus "mengarah" (import path-nya).
- Angka di belakang setiap field (`= 1`, `= 2`, ...) adalah **field number**, dipakai protobuf untuk identifikasi field saat di-encode ke biner — bukan urutan tampilan.
- `service` mendefinisikan RPC. Ada 4 pola komunikasi di gRPC:
  - **Unary**: satu request → satu response.
  - **Client Streaming**: banyak request → satu response (`SendMessage`).
  - **Server Streaming**: satu request → banyak response (`ReceiveMessage`).
  - **Bidirectional Streaming**: banyak request → banyak response, dua arah bersamaan (`Chat`).

Struktur project juga memisahkan proto per domain: [user/user.proto](user/user.proto), [ecommerce/product/product.proto](ecommerce/product/product.proto), [ecommerce/order/order.proto](ecommerce/order/order.proto), [chat/chat.proto](chat/chat.proto).

## 3. Install `protoc` (Protobuf Compiler)

`protoc` adalah compiler yang mem-parsing file `.proto`. Dia sendiri **tidak tahu** cara menghasilkan kode Go — tugas itu didelegasikan ke plugin (langkah berikutnya).

Instalasi `protoc` dilakukan langsung di komputer (bukan lewat `go install`), misalnya lewat installer/binary resmi dari [protobuf releases](https://github.com/protocolbuffers/protobuf/releases) lalu memastikan `protoc` bisa dipanggil dari terminal:

```
protoc --version
```

## 4. Install Plugin untuk Golang

Karena `protoc` tidak tahu cara menulis kode Go, dibutuhkan dua plugin tambahan yang dipasang lewat `go install` (hasilnya berupa executable di `$GOPATH/bin`, harus ada di `PATH`):

```
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

Pembagian tugas plugin:

- **`protoc-gen-go`** → generate struct Go dari `message` (misal `type ChatMessage struct { UserId int64; Content string }`) beserta fungsi encode/decode ke biner protobuf. Output: `*.pb.go`.
- **`protoc-gen-go-grpc`** → generate interface client & server dari `service` (misal `ChatServiceClient`, `ChatServiceServer`) beserta stub pemanggilan RPC-nya. Output: `*_grpc.pb.go`.

Kalau plugin belum terpasang atau tidak ada di `PATH`, akan muncul error saat generate:

```
protoc-gen-go: program not found or is not executable
```

## 5. Generate Kode Go dari `.proto`

Setelah `protoc` dan kedua plugin terpasang, dan `option go_package` sudah ditambahkan di `.proto`, generate kode dengan:

```
protoc --go_out=./pb --go-grpc_out=./pb --proto_path=. --go_opt=paths=source_relative --go-grpc_opt=paths=source_relative chat/chat.proto
```

Penjelasan tiap flag:

- `--go_out=./pb` → folder output untuk hasil `protoc-gen-go` (struct data).
- `--go-grpc_out=./pb` → folder output untuk hasil `protoc-gen-go-grpc` (client/server RPC).
- `--proto_path=.` → root folder tempat `protoc` mencari file `.proto` (dipakai untuk resolve import antar file `.proto`).
- `--go_opt=paths=source_relative` & `--go-grpc_opt=paths=source_relative` → membuat struktur folder hasil generate **mengikuti struktur folder `.proto` sumbernya** (relatif), bukan mengikuti full import path dari `go_package`. Makanya `chat/chat.proto` menghasilkan `pb/chat/chat.pb.go`, bukan langsung rata di `pb/`.

Hasil generate di project ini:

```
pb/chat/chat.pb.go       ← dari protoc-gen-go (struct ChatMessage, ChatResponse, dst)
pb/chat/chat_grpc.pb.go  ← dari protoc-gen-go-grpc (interface ChatServiceClient, ChatServiceServer)
```

Kedua file inilah yang nanti diimport dan diimplementasikan di kode server/client Go — misalnya mengimplementasikan `ChatServiceServer` untuk menjalankan logic `SendMessage`, `ReceiveMessage`, dan `Chat`.

## 6. Ringkasan Alur

```
Tulis .proto (message + service)
        │
        ▼
   protoc (compiler, parsing .proto)
        │
        ├── --go_out       → protoc-gen-go       → *.pb.go       (struct data)
        └── --go-grpc_out  → protoc-gen-go-grpc  → *_grpc.pb.go  (client/server RPC)
        │
        ▼
Implementasikan interface Server di kode Go, jalankan dengan google.golang.org/grpc
```

## 7. Restrukturisasi Folder & Setup Go Module

Semua file `.proto` dipindahkan ke satu folder `proto/` (sebelumnya tersebar di root: `chat/`, `user/`, `ecommerce/`), supaya source `.proto` terpisah jelas dari hasil generate (`pb/`):

```
proto/chat/chat.proto
proto/user/user.proto
proto/ecommerce/product/product.proto
proto/ecommerce/order/order.proto
```

Konsekuensinya, perintah generate berubah `--proto_path`-nya jadi mengarah ke `proto/`:

```
protoc --go_out=./pb --go-grpc_out=./pb --proto_path=./proto --go_opt=paths=source_relative --go-grpc_opt=paths=source_relative proto/chat/chat.proto proto/user/user.proto proto/ecommerce/product/product.proto proto/ecommerce/order/order.proto
```

`go.mod` juga sudah dibuat (`module grpc-course-protobuf`) dengan dependency `google.golang.org/grpc` — wajib ada supaya file-file `*.pb.go` bisa di-import oleh kode Go lain lewat path seperti `grpc-course-protobuf/pb/chat`.

### Bug yang ditemukan: `go_package` tidak konsisten

`product.proto` dan `order.proto` awalnya punya `go_package` **tanpa prefix `pb/`** (misal `grpc-course-protobuf/ecommerce/product`), padahal file hasil generate-nya tetap fisik ada di `pb/ecommerce/product/` (karena `paths=source_relative` mengikuti struktur folder `.proto`, bukan `go_package`). Akibatnya `order.pb.go` men-generate `import "grpc-course-protobuf/ecommerce/product"` — path yang **tidak match** dengan lokasi file sebenarnya, sehingga Go compiler error `no required module provides package`.

**Pelajaran:** `go_package` harus selalu mencerminkan lokasi fisik file hasil generate relatif terhadap module root, konsisten di semua `.proto` dalam satu project. Sudah diperbaiki jadi `grpc-course-protobuf/pb/ecommerce/product` dan `grpc-course-protobuf/pb/ecommerce/order`, lalu di-generate ulang.

## 8. Status Saat Ini

- [x] Semua `.proto` (`chat`, `user`, `ecommerce/product`, `ecommerce/order`) sudah punya `option go_package` yang konsisten dan berhasil di-generate ke `pb/`.
- [x] `go.mod` sudah dibuat (`module grpc-course-protobuf`) dengan dependency `google.golang.org/grpc`.
- [ ] Implementasi server Go yang menjalankan `ChatServiceServer` (unary, client streaming, server streaming, bidirectional streaming).
- [ ] Implementasi client Go untuk memanggil service tersebut.
- [ ] Implementasi server & client untuk `UserService` (unary `CreateUser`).

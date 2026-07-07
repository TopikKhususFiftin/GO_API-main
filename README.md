# Project Golang

API sederhana untuk manajemen data pelanggaran K3.

## Struktur

- `main.go` - server HTTP dengan endpoint `GET`, `POST`, dan `DELETE` untuk `/pelanggaran`
- `main_test.go` - unit test untuk handler API
- `go.mod` - module Go

## Endpoint

### GET /pelanggaran
Ambil semua data pelanggaran.

### GET /pelanggaran/{id}
Ambil data pelanggaran berdasarkan `id`.

### POST /pelanggaran
Tambah data pelanggaran baru.

Body JSON contoh:

```json
{
  "jenis": "Tidak Pakai Sepatu Keselamatan",
  "sanksi": "Teguran Tertulis"
}
```

### DELETE /pelanggaran/{id}
Hapus pelanggaran berdasarkan `id`.

## Menjalankan server

```powershell
cd d:\Project Golang
go run main.go
```

Server akan berjalan di `http://localhost:8080`.

## Contoh request

### Menggunakan PowerShell

```powershell
Invoke-RestMethod -Uri "http://localhost:8080/pelanggaran" -Method Get

Invoke-RestMethod -Uri "http://localhost:8080/pelanggaran" -Method Post -ContentType "application/json" -Body '{"jenis":"Tidak Pakai Sepatu Keselamatan","sanksi":"Teguran Tertulis"}'

Invoke-RestMethod -Uri "http://localhost:8080/pelanggaran/1" -Method Delete
```

### Menggunakan curl.exe

```powershell
curl.exe -X POST "http://localhost:8080/pelanggaran" -H "Content-Type: application/json" -d '{"jenis":"Tidak Pakai Sepatu Keselamatan","sanksi":"Teguran Tertulis"}'

curl.exe -X DELETE "http://localhost:8080/pelanggaran/1"
```

## Menjalankan test

```powershell
go test -cover
```

## Catatan

Pastikan port `8080` tidak dipakai oleh aplikasi lain sebelum menjalankan server.

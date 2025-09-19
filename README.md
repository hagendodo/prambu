# Prambu - SSH Manager CLI

`prambu` adalah CLI berbasis Go untuk mengelola koneksi SSH kamu dengan cepat di WSL/Linux.  
Mendukung connect server, register, edit, dan delete server via menu interaktif atau SSH key/password.

## Prerequisites

- **Go** (versi 1.20 atau lebih baru direkomendasikan)  
- **SSH client** sudah terinstall di sistem (`ssh`)  
- **SSH key** jika ingin menggunakan login key-based  

## Fitur

- Connect ke server dengan SSH key atau password
- Register server baru tanpa edit YAML manual
- Edit atau hapus server dari CLI
- Binary tunggal, konfigurasi tersimpan di `~/.prambu/config.yaml`

## Instalasi

1. Clone repo:

```bash
git clone https://github.com/<username>/prambu.git
cd prambu
````

2. Install dependencies dan build binary:

```bash
go mod tidy
go build -o prambu main.go
sudo mv prambu /usr/local/bin/
```

3. Jalankan CLI:

```bash
prambu
```

4. Config YAML default berada di:

```
~/.prambu/config.yaml
```

> **Catatan:** jangan commit file config lokal ke GitHub, gunakan `.gitignore`.

## Contoh Config YAML

```yaml
servers:
  - name: prod
    host: root@xxx.xxx.xx.x
    key: /home/user/.ssh/id_rsa
  - name: dev
    host: root@xxx.xxx.xx.xx
    key: ""
```

## License

MIT License

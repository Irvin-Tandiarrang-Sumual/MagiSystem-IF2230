# MAGI System: OSI Layer Network Simulator

<p align="center">
  <img src="https://raw.githubusercontent.com/TomaszRewak/MAGI/master/examples/example_1.gif" width=800/>
</p>

**STATUS: DARURAT LEVEL 1 (SITUASI MERAH)**

**LOKASI: Markas Besar NERV, Tokyo-3 (Geofront)**

Malaikat ke-11, Ireul, telah menginfeksi dan menghancurkan seluruh protokol komunikasi standar NERV. Komandan Ikari telah memberikan mandat mutlak: kru teknis elit Divisi Jaringan harus membangun kembali seluruh sistem komunikasi MAGI dari titik nol. Kehancuran Tokyo-3 menanti jika ada satu *bit* saja yang salah dalam implementasi ini.

---

## Deskripsi Proyek

MAGI System merupakan simulator jaringan berbasis CLI yang dibangun menggunakan bahasa Go. Simulator ini mengimplementasikan beberapa komponen utama jaringan komputer

Fitur utama yang tersedia:

* Simulasi device jaringan:
  * Host
  * Switch
  * Router

* Simulasi layer OSI:
  * Ethernet Frame
  * ARP
  * IPv4
  * ICMP
  * TCP
  * DHCP
  * DNS
  * HTTP

* Konfigurasi topologi menggunakan file JSON
* Interactive CLI simulator
* VLAN support
* Routing table support
* TCP connection management
* Simple web server simulation

---

## Prerequisites & Setup

* **Bahasa Pemrograman:** Go.
* Dependency Management: Go Modules
* Interface: Command Line Interface (CLI)

* Pilihan bahasa pemrograman memengaruhi *Language Multiplier* pada penilaian akhir.
* Penggunaan *Large Language Models* (LLM) diizinkan sebagai asisten belajar, namun setiap baris kode wajib dipahami seutuhnya.
* Gagal menjelaskan alur eksekusi saat demonstrasi akan dianggap sebagai plagiarisme.
* **DILARANG** menggunakan API jaringan bawaan sistem operasi atau *library* simulasi jaringan pihak ketiga.

---

## Struktur Repository

```text
.
├── app/                # State dan logika aplikasi utama
├── cli/                # Command line handler dan parser command
├── core/               # Struktur inti simulator
├── devices/            # Implementasi host, switch, router
├── dto/                # Data transfer object
├── errs/               # Custom error handling
├── gui/                # Placeholder GUI
├── layer2/             # Ethernet, VLAN, ARP
├── layer3/             # IPv4, ICMP, routing
├── layer4/             # TCP implementation
├── layer7/             # DHCP, DNS, HTTP, MagiSocket
├── mapper/             # Mapper utility
├── middleboxes/        # Placeholder middleboxes
├── topology/           # File konfigurasi topologi JSON
├── utils/              # Utility helper
├── www/                # Static web files
├── main.go             # Entry point program
├── Makefile            # Build dan run automation
└── go.mod              # Go module configuration
```

---

## Cara Menjalankan Program

### Prerequisites

Pastikan perangkat telah memiliki:

- Go versi 1.22 atau lebih baru
- GNU Make

Verifikasi instalasi:

```bash
go version
make --version
```

### Instalasi Dependencies

Project ini menggunakan Go Modules untuk dependency management.

Jalankan perintah berikut pada root repository:

```bash
go mod tidy
```

### Menjalankan Simulator

Simulator menyediakan `Makefile` pada root repository sehingga program dapat dijalankan menggunakan:

```bash
make run
```

Alternatif manual:

```bash
go run main.go
```

### Interactive CLI

Setelah program berhasil dijalankan, simulator akan masuk ke mode interactive prompt:

```text
Magi>
```

CLI digunakan untuk:

- Memuat file topologi JSON
- Menjalankan simulasi jaringan
- Mengirim packet
- Melakukan ping
- Melihat ARP table
- Melihat routing table
- Menginspeksi device jaringan

Contoh penggunaan:

```text
Magi> load topology/test.json
Magi> show devices
Magi> ping 192.168.1.1
```

Program akan berhenti setelah user menjalankan command:

```text
exit
```

* [Jelaskan langkah-langkah instalasi *dependencies* jika ada kelompok Anda menggunakan *library* eksternal khusus untuk antarmuka/visualisasi]
* Simulator diwajibkan menyediakan sebuah `Makefile` atau skrip `run.sh` di *root repository*.
* Asisten hanya akan mengeksekusi perintah `make run` atau `./run.sh` untuk memulai CLI Simulator.
* Program tidak boleh berhenti secara otomatis, melainkan harus masuk ke mode *interactive prompt* (contoh: `Magi>`) untuk memuat konfigurasi JSON dan menerima instruksi jaringan.

---

## Daftar Periksa Pencapaian (Milestones)

Centang (*checklist*) kotak di bawah ini sesuai dengan *layer* yang telah kelompok kalian selesaikan:

* [x] **Milestone 0: Fondasi Simulasi** - Pembuatan kelas fisik (*Interface*, *Link*), struktur dasar *Packet* yang mendukung konversi ke *byte* mentah, dan memuat topologi JSON.
* [x] **Milestone 1: Data Link Layer (L2)** - Implementasi *Ethernet Frame*, logika *Switching* (*VLAN-aware*), dan antrean IP Packet menggunakan *ARP Cache*.
* [x] **Milestone 2: Network Layer (L3)** - Implementasi resolusi *Longest Prefix Match Routing*, *Inter-VLAN Routing*, modifikasi parameter TTL, kalkulasi *Checksum* IPv4, dan pengiriman *ICMP Error Messages*.
* [x] **Milestone 3: Transport Layer (L4)** - Penyusunan *State Machine* TCP (*3-Way Handshake*, *Receive Buffers*, *4-Way Teardown*), protokol UDP, dan kalkulasi *Pseudo-Header*.
* [x] **Milestone 4: Application Layer (L7)** - Pembuatan *Wrapper API* `MagiSocket` untuk mengabstraksi komunikasi OS, serta perakitan layanan mandiri DHCP, DNS, dan server HTTP.
* [ ] **Milestone 5: Fitur Bonus** - [Sebutkan fitur lanjutan yang kelompok Anda targetkan, misal: *Topology Visualizer*, *IP Fragmentation*, *ACL*, *NAT/PAT*, *RIPv2*, atau *Asynchronous Engine*].

## Pembagian Tugas

[Deskripsikan dengan jelas anggota kelompok dan *milestone* yang mereka kerjakan, ini wajib diisi sesuai instruksi pengumpulan repositori.]

* **Irvin Tandiarrang Sumual (13524030):** Milestone 0: Fondasi Simulasi
* **Bernhard Aprillio Pramana (13524074):** Milestone 4: Application Layer (L7) : UDP Wrapper, DHCP Message Struct, DHCP Server, DHCP Client, DNS Service, CLI Integration, Testing
* **Moreno Syawali Ganda Sugita (13524096):** Milestone 4: Application Layer (L7) : TCP Wrapper, HTTP Server - Lifecycle, HTTP Server - Parser & Response, HTTP Client, CLI Integration, Testing
* **Jennifer Khang (13524110):** Milestone 1: Data Link Layer (L2), Milestone 2: Network Layer (L3), Milestone 3: Transport Layer (L4), 

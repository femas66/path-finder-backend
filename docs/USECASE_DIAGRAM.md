# Use Case Diagram — Path Finder Backend

Dokumen ini menyajikan **Use Case Diagram** untuk sistem **Path Finder Backend** berdasarkan daftar aktor, hak akses (*role middleware*), dan fitur aktual pada [route.go](../internal/delivery/http/route/route.go).

> **Catatan:** Dokumen ini khusus memuat **Use Case Diagram** (tanpa *Use Case Description*).

---

## 1. Diagram Use Case Sistem

```mermaid
flowchart LR
    %% Actors
    MHS["Mahasiswa"]
    MTR["Mitra"]
    ADM["Admin"]

    %% System Boundary
    subgraph SYS["Sistem Path Finder"]
        direction TB
        UC01(["UC01: Registrasi Akun Mahasiswa"])
        UC02(["UC02: Login"])
        UC03(["UC03: Lupa & Reset Password"])
        UC04(["UC04: Kelola Token Notifikasi FCM"])
        UC05(["UC05: Lihat Katalog & Detail Lowongan"])
        UC06(["UC06: Kelola Profil Mahasiswa"])
        UC07(["UC07: Kelola Cerita Diri"])
        UC08(["UC08: Dapatkan Rekomendasi Magang"])
        UC09(["UC09: Lamar Lowongan Magang"])
        UC10(["UC10: Lihat Riwayat & Status Lamaran"])
        UC11(["UC11: Verifikasi Kode Undangan Mitra"])
        UC12(["UC12: Klaim Kode Undangan Mitra"])
        UC13(["UC13: Onboarding & Kelola Profil Mitra"])
        UC14(["UC14: Kelola Lowongan Magang"])
        UC15(["UC15: Lihat Daftar Pelamar"])
        UC16(["UC16: Keputusan Seleksi Lamaran"])
        UC17(["UC17: Lihat Dashboard & Statistik Sistem"])
        UC18(["UC18: Kelola Data Mahasiswa"])
        UC19(["UC19: Kelola Kode Undangan Mitra"])
    end

    %% Associations: Mahasiswa
    MHS --- UC01
    MHS --- UC02
    MHS --- UC03
    MHS --- UC04
    MHS --- UC05
    MHS --- UC06
    MHS --- UC07
    MHS --- UC08
    MHS --- UC09
    MHS --- UC10

    %% Associations: Mitra
    MTR --- UC02
    MTR --- UC03
    MTR --- UC04
    MTR --- UC05
    MTR --- UC11
    MTR --- UC12
    MTR --- UC13
    MTR --- UC14
    MTR --- UC15
    MTR --- UC16

    %% Associations: Admin
    ADM --- UC02
    ADM --- UC03
    ADM --- UC04
    ADM --- UC05
    ADM --- UC17
    ADM --- UC18
    ADM --- UC19

    %% Include & Extend Relationships
    UC12 -.->|"«include»"| UC11
    UC09 -.->|"«extend»"| UC05
    UC16 -.->|"«extend»"| UC15
```

---

## 2. Daftar Ringkas Aktor

| Aktor | Peran dalam Sistem |
| --- | --- |
| `Mahasiswa` | Pengguna pencari magang yang dapat mendaftar, mengelola profil, menulis cerita diri, mendapatkan rekomendasi, melihat katalog lowongan, dan melamar magang. |
| `Mitra` | Perusahaan penyedia magang yang mendaftar melalui kode undangan, mengelola profil perusahaan & lowongan magang, serta menyeleksi pelamar. |
| `Admin` | Pengelola sistem yang memantau dashboard & statistik, mengelola data mahasiswa, serta menerbitkan dan membatalkan kode undangan mitra. |

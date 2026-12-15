# Use Case Description — Path Finder Backend

Dokumen ini berisi **Use Case Description** dalam format tabel untuk seluruh **19 Use Case (`UC01`–`UC19`)** yang mengacu pada [USECASE_DIAGRAM.md](./USECASE_DIAGRAM.md) dan implementasi aktual pada proyek **Path Finder Backend**.

---

### UC01 — Mendaftarkan Akun Mahasiswa

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Mendaftarkan Akun Mahasiswa |
| **Use Case ID** | `UC01` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Mahasiswa |
| **Brief Description** | Memungkinkan calon mahasiswa membuat akun baru pada sistem melalui registrasi publik. |
| **Importance Level** | High |
| **Stakeholder** | Mahasiswa, Admin |
| **Trigger** | **External** — Calon mahasiswa mengirimkan formulir registrasi berisi nama, email, dan kata sandi. |

---

### UC02 — Melakukan Login

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Melakukan Login |
| **Use Case ID** | `UC02` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Mahasiswa, Mitra, Admin |
| **Brief Description** | Memverifikasi kredensial pengguna untuk memberikan akses terautentikasi sesuai peran masing-masing. |
| **Importance Level** | High |
| **Stakeholder** | Mahasiswa, Mitra, Admin |
| **Trigger** | **External** — Pengguna memasukkan email dan kata sandi untuk masuk ke sistem. |

---

### UC03 — Mereset Kata Sandi

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Mereset Kata Sandi |
| **Use Case ID** | `UC03` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Mahasiswa, Mitra, Admin |
| **Brief Description** | Memungkinkan pengguna memulihkan akses akun dengan meminta kode OTP email, memverifikasinya, dan menetapkan kata sandi baru. |
| **Importance Level** | High |
| **Stakeholder** | Mahasiswa, Mitra, Admin |
| **Trigger** | **External** — Pengguna mengajukan permintaan lupa kata sandi menggunakan email terdaftar. |

---

### UC04 — Mengelola Token Notifikasi FCM

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Mengelola Token Notifikasi FCM |
| **Use Case ID** | `UC04` |
| **Use Case Type** | Overview, Real |
| **Primary Actor** | Mahasiswa, Mitra, Admin |
| **Brief Description** | Menyimpan, memperbarui, atau menghapus token perangkat FCM milik pengguna untuk keperluan pengiriman *push notification*. |
| **Importance Level** | Low |
| **Stakeholder** | Mahasiswa, Mitra, Admin |
| **Trigger** | **External** — Perangkat pengguna mengirimkan pembaruan atau penghapusan token FCM saat login/logout. |

---

### UC05 — Melihat Katalog & Detail Lowongan

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Melihat Katalog & Detail Lowongan |
| **Use Case ID** | `UC05` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Mahasiswa, Mitra, Admin |
| **Brief Description** | Menampilkan daftar katalog lowongan magang aktif beserta pencarian, filter kategori, dan informasi detail tiap lowongan. |
| **Importance Level** | High |
| **Stakeholder** | Mahasiswa, Mitra, Admin |
| **Trigger** | **External** — Pengguna membuka halaman daftar lowongan atau memilih salah satu lowongan untuk melihat detailnya. |

---

### UC06 — Mengelola Profil Mahasiswa

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Mengelola Profil Mahasiswa |
| **Use Case ID** | `UC06` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Mahasiswa |
| **Brief Description** | Memungkinkan mahasiswa melihat dan memperbarui data profil pribadi, termasuk foto profil, lokasi, CV, dan tautan portofolio. |
| **Importance Level** | High |
| **Stakeholder** | Mahasiswa, Mitra |
| **Trigger** | **External** — Mahasiswa membuka halaman profil dan mengirimkan pembaruan data profilnya. |

---

### UC07 — Mengelola Cerita Diri

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Mengelola Cerita Diri |
| **Use Case ID** | `UC07` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Mahasiswa |
| **Brief Description** | Memungkinkan mahasiswa menulis, membaca kembali, dan memperbarui narasi cerita diri (50–2000 karakter) untuk bahan analisis rekomendasi. |
| **Importance Level** | High |
| **Stakeholder** | Mahasiswa |
| **Trigger** | **External** — Mahasiswa mengirimkan atau memperbarui teks cerita diri melalui halaman cerita. |

---

### UC08 — Mendapatkan Rekomendasi Magang

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Mendapatkan Rekomendasi Magang |
| **Use Case ID** | `UC08` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Mahasiswa |
| **Brief Description** | Menghasilkan daftar rekomendasi lowongan magang aktif yang paling sesuai berdasarkan cerita diri terbaru milik mahasiswa. |
| **Importance Level** | High |
| **Stakeholder** | Mahasiswa, Mitra |
| **Trigger** | **External** — Mahasiswa meminta rekomendasi magang dengan menyertakan persetujuan (*consent*) pemrosesan cerita diri. |

---

### UC09 — Melamar Lowongan Magang

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Melamar Lowongan Magang |
| **Use Case ID** | `UC09` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Mahasiswa |
| **Brief Description** | Memungkinkan mahasiswa dengan profil lengkap dan tanpa lamaran aktif mengajukan lamaran pada lowongan yang dimiliki mitra. |
| **Importance Level** | High |
| **Stakeholder** | Mahasiswa, Mitra, Admin |
| **Trigger** | **External** — Mahasiswa mengajukan lamaran pada lowongan magang mitra yang dipilih. |

---

### UC10 — Melihat Riwayat & Status Lamaran

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Melihat Riwayat & Status Lamaran |
| **Use Case ID** | `UC10` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Mahasiswa |
| **Brief Description** | Menampilkan daftar seluruh lamaran magang yang pernah diajukan mahasiswa beserta status seleksinya (`pending`, `accepted`, atau `rejected`). |
| **Importance Level** | Medium |
| **Stakeholder** | Mahasiswa |
| **Trigger** | **External** — Mahasiswa membuka halaman riwayat lamaran magang. |

---

### UC11 — Memverifikasi Kode Undangan Mitra

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Memverifikasi Kode Undangan Mitra |
| **Use Case ID** | `UC11` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Mitra |
| **Brief Description** | Memeriksa validitas kode undangan 6 digit untuk memastikan kode masih aktif, belum digunakan, belum dibatalkan, dan belum kedaluwarsa. |
| **Importance Level** | Medium |
| **Stakeholder** | Mitra, Admin |
| **Trigger** | **External** — Calon mitra memasukkan kode undangan 6 digit pada halaman pendaftaran mitra. |

---

### UC12 — Mengklaim Kode Undangan Mitra

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Mengklaim Kode Undangan Mitra |
| **Use Case ID** | `UC12` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Mitra |
| **Brief Description** | Menukarkan kode undangan aktif secara atomik untuk mendaftarkan akun mitra baru dan masuk ke tahap *onboarding* profil. |
| **Importance Level** | High |
| **Stakeholder** | Mitra, Admin |
| **Trigger** | **External** — Calon mitra mengirimkan kode undangan 6 digit beserta email dan kata sandi akun baru. |

---

### UC13 — Melengkapi & Mengelola Profil Mitra

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Melengkapi & Mengelola Profil Mitra |
| **Use Case ID** | `UC13` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Mitra |
| **Brief Description** | Memungkinkan mitra menyelesaikan *onboarding* profil perusahaan serta melihat dan memperbarui data identitas perusahaan. |
| **Importance Level** | High |
| **Stakeholder** | Mitra, Mahasiswa, Admin |
| **Trigger** | **External** — Mitra mengisi formulir *onboarding* setelah klaim undangan atau memperbarui profil perusahaan. |

---

### UC14 — Mengelola Lowongan Magang

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Mengelola Lowongan Magang |
| **Use Case ID** | `UC14` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Mitra |
| **Brief Description** | Memungkinkan mitra membuat, melihat daftar, mengubah detail atau status (`aktif`/`ditutup`), dan menghapus lowongan miliknya yang tidak memiliki pelamar aktif. |
| **Importance Level** | High |
| **Stakeholder** | Mitra, Mahasiswa, Admin |
| **Trigger** | **External** — Mitra mengakses menu manajemen lowongan untuk menambah, mengubah, atau menghapus lowongan. |

---

### UC15 — Melihat Daftar Pelamar

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Melihat Daftar Pelamar |
| **Use Case ID** | `UC15` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Mitra |
| **Brief Description** | Menampilkan daftar mahasiswa yang melamar pada lowongan milik mitra beserta detail profil pelamar dan opsi filter per lowongan. |
| **Importance Level** | High |
| **Stakeholder** | Mitra, Mahasiswa |
| **Trigger** | **External** — Mitra membuka halaman daftar pelamar pada dashboard mitra. |

---

### UC16 — Menentukan Keputusan Seleksi Lamaran

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Menentukan Keputusan Seleksi Lamaran |
| **Use Case ID** | `UC16` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Mitra |
| **Brief Description** | Memungkinkan mitra menetapkan keputusan final (`accepted` atau `rejected`) terhadap lamaran berstatus `pending` pada lowongan miliknya. |
| **Importance Level** | High |
| **Stakeholder** | Mitra, Mahasiswa, Admin |
| **Trigger** | **External** — Mitra memilih aksi terima atau tolak pada lamaran mahasiswa yang berstatus `pending`. |

---

### UC17 — Melihat Dashboard & Statistik Sistem

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Melihat Dashboard & Statistik Sistem |
| **Use Case ID** | `UC17` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Admin |
| **Brief Description** | Menampilkan ringkasan metrik pengguna, lowongan, lamaran, cerita diri, undangan mitra, kategori lowongan, perusahaan teratas, dan tren bulanan. |
| **Importance Level** | Medium |
| **Stakeholder** | Admin |
| **Trigger** | **External** — Admin membuka halaman dashboard atau statistik sistem. |

---

### UC18 — Mengelola Data Mahasiswa

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Mengelola Data Mahasiswa |
| **Use Case ID** | `UC18` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Admin |
| **Brief Description** | Memungkinkan admin menambah, mencari, melihat detail, memperbarui, dan menghapus data akun mahasiswa pada sistem. |
| **Importance Level** | High |
| **Stakeholder** | Admin, Mahasiswa |
| **Trigger** | **External** — Admin mengakses menu manajemen mahasiswa untuk melakukan operasi pengelolaan data. |

---

### UC19 — Mengelola Kode Undangan Mitra

| Atribut | Deskripsi |
| --- | --- |
| **Use Case Name** | Mengelola Kode Undangan Mitra |
| **Use Case ID** | `UC19` |
| **Use Case Type** | Overview, Essential |
| **Primary Actor** | Admin |
| **Brief Description** | Memungkinkan admin menerbitkan kode undangan mitra 6 digit baru, memantau daftar beserta statusnya, dan membatalkan (*revoke*) undangan yang masih aktif. |
| **Importance Level** | High |
| **Stakeholder** | Admin, Mitra |
| **Trigger** | **External** — Admin membuat, meninjau, atau membatalkan kode undangan mitra pada panel admin. |

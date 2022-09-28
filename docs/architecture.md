# Architecture Document: WMS Lite (Warehouse Management System Lite)

## 1. Background & Problem Statement

Di gudang cabang, sering terjadi selisih pencatatan inventaris antara tim operasional lapangan dengan tim purchasing pusat. Setiap kali tim melakukan stock opname mingguan, Pak Bambang (Kepala Gudang) harus mencetak berlembar-lembar kertas Excel spreadsheet untuk dicocokkan secara manual dengan barang fisik yang ada di rak-rak gudang.

Proses manual ini menimbulkan beberapa masalah utama:
- Barang rusak (*damaged*) dan barang retur sering kali tercampur dengan stok komersil yang siap jual.
- Barang dalam status karantina (*quarantine*) tidak terlacak lokasinya secara jelas.
- Terjadi penundaan atau kesalahan pengiriman karena tidak ada sistem penentu urutan pengambilan barang berdasarkan metode First-In, First-Out (FIFO).
- Stok gantung (*pending/allocated*) akibat proses mutasi antar gudang (*inter-warehouse transfer*) tidak terpantau secara real-time.

WMS Lite dirancang untuk memecahkan masalah ini dengan menyediakan aplikasi berbasis web yang ringan, cepat diakses menggunakan koneksi intranet kantor, serta memiliki pelacakan lokasi berbasis *bin* dan *rack* visual.

---

## 2. Technology Stack

Untuk memastikan aplikasi ini berjalan cepat, mudah dipelihara oleh tim IT internal yang ramping, dan dapat dideploy dengan mudah ke server lokal, kami memilih teknologi berikut:

- **Backend Engine:** Go 1.17 (standard library preferred, simple routing with `http.ServeMux` via dynamic routing mappings).
- **Database:** PostgreSQL 14 (untuk mendukung transaction safety saat mutasi barang dan pencatatan stock opname).
- **Frontend Interface:** HTMX + AlpineJS 3.x + Tailwind CSS 3.0. 
  *Pendekatan HTMX dipilih untuk menghindari kompleksitas Single Page Application (SPA) seperti React/Vue yang memerlukan build step rumit dan overhead transfer state yang besar di jaringan intranet kantor. HTMX melakukan server-side rendering (SSR) dengan partial HTML swap untuk menjaga responsivitas UI tetap tinggi.*
- **Timezone:** Ditetapkan secara default ke `Asia/Jakarta` (WIB) untuk sinkronisasi waktu operasional gudang dan tanggal laporan mutasi.

---

## 3. Data Model (PostgreSQL 14 Relational Schema)

Sistem ini menggunakan skema relasional terstruktur untuk menjamin integritas data stok di setiap level lokasi penyimpanan:

```
  [Warehouse] 1 ---> * [Rack] 1 ---> * [Bin] 1 ---> * [Inventory Stock]
```

### Database Tables:

1. **`warehouses`**
   - Menyimpan daftar gudang fisik (misal: Gudang Utama, Gudang Transit, Gudang Retur).
   - Columns: `id` (PK), `nama` (VARCHAR), `lokasi` (TEXT), `kapasitas_m3` (NUMERIC).

2. **`racks`**
   - Lorong atau rak spesifik di dalam gudang.
   - Columns: `id` (PK), `warehouse_id` (FK), `kode_rak` (VARCHAR), `zona` (VARCHAR).

3. **`bins`**
   - Kotak spesifik (*bin location*) di dalam rak tempat meletakkan barang.
   - Columns: `id` (PK), `rack_id` (FK), `kode_bin` (VARCHAR), `volume_maks_m3` (NUMERIC), `volume_terisi_m3` (NUMERIC).

4. **`items`**
   - Master data barang.
   - Columns: `id` (PK), `sku` (VARCHAR, Unique), `nama` (VARCHAR), `kategori` (VARCHAR), `unit` (VARCHAR), `threshold_stok` (INT).

5. **`inventory_stocks`**
   - Posisi stok barang yang saat ini berada di dalam bin.
   - Columns: `id` (PK), `bin_id` (FK), `item_id` (FK), `batch_no` (VARCHAR), `qty` (INT), `status` (VARCHAR: `available`, `damaged`, `quarantine`), `received_at` (TIMESTAMP).

6. **`purchase_orders`**
   - Dokumen referensi pemesanan barang dari purchasing.
   - Columns: `id` (PK), `po_number` (VARCHAR, Unique), `supplier` (VARCHAR), `status` (VARCHAR).

7. **`receiving_logs`**
   - Catatan transaksi penerimaan barang masuk ke gudang berdasarkan PO.
   - Columns: `id` (PK), `purchase_order_id` (FK), `operator` (VARCHAR), `received_at` (TIMESTAMP).

8. **`receiving_items`**
   - Rincian barang yang diterima dan diletakkan ke dalam bin penyimpanan tertentu.
   - Columns: `id` (PK), `receiving_log_id` (FK), `item_id` (FK), `bin_id` (FK), `qty_received` (INT), `status` (VARCHAR).

9. **`transfer_requests`**
   - Pengajuan mutasi barang antar gudang.
   - Columns: `id` (PK), `source_warehouse_id` (FK), `target_warehouse_id` (FK), `status` (VARCHAR: `draft`, `pending`, `approved`, `completed`), `pic` (VARCHAR), `requested_at` (TIMESTAMP).

10. **`transfer_items`**
    - Rincian kuantitas barang dalam dokumen mutasi.
    - Columns: `id` (PK), `transfer_request_id` (FK), `item_id` (FK), `qty` (INT).

11. **`stock_opnames`**
    - Dokumen pelaksanaan verifikasi stok fisik mingguan/bulanan.
    - Columns: `id` (PK), `warehouse_id` (FK), `pic` (VARCHAR), `tanggal_opname` (DATE), `status` (VARCHAR: `draft`, `reconciled`).

12. **`opname_details`**
    - Rincian perbandingan antara data sistem dengan perhitungan fisik di lapangan.
    - Columns: `id` (PK), `stock_opname_id` (FK), `bin_id` (FK), `item_id` (FK), `qty_sistem` (INT), `qty_fisik` (INT), `selisih` (INT).

13. **`stock_movements`**
    - Audit log lengkap untuk setiap perpindahan stok barang.
    - Columns: `id` (PK), `item_id` (FK), `src_bin_id` (FK, Nullable), `dest_bin_id` (FK, Nullable), `qty` (INT), `tipe_mutasi` (VARCHAR: `receiving`, `issuing`, `transfer`, `opname_adjustment`, `status_change`), `operator` (VARCHAR), `created_at` (TIMESTAMP).

---

## 4. Software Architecture Pattern

Aplikasi ini menggunakan arsitektur berlapis (layered architecture) yang umum digunakan untuk memudahkan pemisahan tanggung jawab (Separation of Concerns):

```
                 [ Web Browser ] (HTMX / AlpineJS)
                        │
                        ▼
               [ internal/handler ] (Router & Template Renderer)
                        │
                        ▼
               [ internal/service ] (Business Logic & FIFO Calculation)
                        │
                        ▼
             [ internal/repository ] (Raw SQL queries with Database)
                        │
                        ▼
                 [ PostgreSQL 14 ]
```

- **Entry Point (`cmd/wms-lite/main.go`):** Membaca konfigurasi dari environment variable, menginisialisasi koneksi database PostgreSQL, mendaftarkan rute HTTP ke `http.ServeMux`, dan menjalankan server web.
- **Handlers (`internal/handler`):** Bertanggung jawab memproses input HTTP, validasi form, otentikasi session sederhana, memanggil core service yang tepat, serta merender file template HTML (Tailwind & AlpineJS) secara penuh atau parsial sesuai request HTMX.
- **Services (`internal/service`):** Menyimpan aturan bisnis inti aplikasi, seperti logika alokasi FIFO (*First-In, First-Out picking*), kalkulasi volume sisa pada kontainer bin, deteksi ambang batas stok minimum (*low stock alerts*), serta validasi rekonsiliasi stock opname.
- **Repositories (`internal/repository`):** Berinteraksi langsung dengan database PostgreSQL menggunakan standard database driver (`database/sql`) dan menjalankan raw SQL queries untuk menjamin kecepatan performa query tanpa beban ORM.

---

## 5. Key Operational Flows

### A. Goods Receiving (Penerimaan Barang)
1. Operator gudang mencocokkan kiriman fisik dengan Purchase Order (PO).
2. Membuka menu `GET /receiving` untuk memilih PO yang bersangkutan.
3. Menginput detail penerimaan barang, memilih *bin* penempatan, mendeteksi jika ada barang rusak (*damaged*) atau perlu ditaruh di area karantina (*quarantine*).
4. Sistem menyimpan record penerimaan barang, menambah `inventory_stocks` sesuai bin yang dipilih, dan menulis log ke `stock_movements`.

### B. FIFO Picking Suggestion (Pengeluaran Barang)
1. Saat membuat perintah pengeluaran barang (`GET /issuing/fifo-suggestion`), operator memasukkan SKU barang dan jumlah kuantitas yang dibutuhkan.
2. Service layer menjalankan algoritma pencarian stok aktif di tabel `inventory_stocks` dengan filter `status = 'available'` dan mengurutkannya berdasarkan tanggal penerimaan paling lampau (`received_at ASC`).
3. Sistem menghasilkan daftar visual rekomendasi bin lokasi beserta kuantitas yang harus diambil agar prinsip FIFO terjaga.
4. Setelah disetujui, operator mengeksekusi dispatch untuk memotong stok fisik dan memperbarui audit log.

### C. Stock Opname & Reconciliation
1. Admin membuat siklus opname baru melalui `GET /opname`.
2. Sistem membekukan visual pencatatan dan merekam status quantity buku saat ini (`qty_sistem`) untuk bin lokasi di gudang terpilih.
3. Operator lapangan memeriksa rak secara fisik, lalu admin menginputkan kuantitas aktual (`qty_fisik`) via `POST /opname/verify`.
4. Sistem secara otomatis menghitung `selisih`. Jika admin melakukan persetujuan rekonsiliasi, data `inventory_stocks` akan disesuaikan secara otomatis dan menghasilkan log histori mutasi penyesuaian.

---

## 6. Implementation Notes & Limitations

- **Tidak ada Generics:** Dikarenakan proyek ini dikembangkan dengan basis awal Go 1.17, tidak ada penggunaan tipe generic (`[T]`) dalam kode backend untuk memastikan kompabilitas build tool yang digunakan di infrastruktur server internal saat ini.
- **Audit Trails:** Semua manipulasi kuantitas stok harus melalui mekanisme pencatatan baris baru di tabel `stock_movements` untuk menghindari kecurigaan manipulasi data dan mempermudah pelacakan jika terjadi selisih stok di kemudian hari.
- **Otentikasi Sederhana:** Menggunakan cookie session sederhana berbasis server untuk mempermudah operasional login staff gudang.
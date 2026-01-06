# Database Backup Documentation

## 📦 File Backup

File `backup_portfolio_db.sql` adalah backup lengkap database PostgreSQL portfolio yang berisi:

- **Schema Database**: Semua tabel (projects, experiences, contacts)
- **Indexes**: Index untuk optimasi query
- **Data**: Semua data proyek dan pengalaman kerja
- **Metadata**: Komentar tabel dan konfigurasi

## 📅 Informasi Backup

- **Generated**: January 6, 2026
- **Database**: portfolio_db
- **PostgreSQL Version**: 18.1
- **Size**: ~6.6 KB

## 🔄 Cara Menggunakan Backup

### 1. Restore Database Baru (Fresh Install)

```bash
# Buat database baru
createdb -U postgres portfolio_db

# Restore dari backup
psql -U postgres -d portfolio_db -f backup_portfolio_db.sql
```

### 2. Restore Database yang Sudah Ada (Overwrite)

```bash
# Drop database lama
dropdb -U postgres portfolio_db

# Buat database baru
createdb -U postgres portfolio_db

# Restore dari backup
psql -U postgres -d portfolio_db -f backup_portfolio_db.sql
```

### 3. Restore di Windows dengan Path Lengkap

```powershell
# Restore menggunakan psql dengan path lengkap
& "C:\Program Files\PostgreSQL\18\bin\psql.exe" -U postgres -d portfolio_db -f backup_portfolio_db.sql
```

## 🔧 Membuat Backup Baru

### Menggunakan pg_dump

```bash
# Linux/Mac
pg_dump -U postgres -d portfolio_db -f backup_portfolio_db_new.sql

# Windows PowerShell
$env:PGPASSWORD="postgres"; & "C:\Program Files\PostgreSQL\18\bin\pg_dump.exe" -U postgres -d portfolio_db -f backup_portfolio_db_new.sql
```

### Menggunakan pgAdmin (GUI)

1. Buka pgAdmin dan connect ke server PostgreSQL
2. Klik kanan pada database `portfolio_db`
3. Pilih **Backup...**
4. Di dialog Backup:
   - Format: **Plain** (untuk file .sql readable)
   - Filename: Pilih lokasi dan nama file
   - Encoding: **UTF8**
5. Klik **Backup**

## 📊 Isi Database

### Tabel Projects

Database backup berisi data proyek portfolio:

- Project App Portfolio (Go, HTML, CSS, JS, SQL)
- Project App Inventaris CLI (Go, CLI, CMD, SQL)
- Project App Todo List CLI (Go, CLI, CMD)
- Project App CLI Scripting OS (Shell, CMD)

### Tabel Experiences

Database backup berisi data pengalaman kerja:

- Tech Innovators Ltd. - Senior Full-Stack Developer (2022-present)
- Digital Solutions Inc. - Full-Stack Developer (2020-2021)
- StartUp Ventures - Junior Web Developer (2019-2020)

### Tabel Contacts

Tabel untuk menyimpan form submission dari website (kosong di backup awal).

## ⚠️ Catatan Penting

### Sebelum Restore

1. **Backup data existing**: Jika database sudah berisi data penting, backup terlebih dahulu
2. **Check PostgreSQL version**: Pastikan versi PostgreSQL compatible
3. **Verify permissions**: User postgres harus memiliki permission untuk create database

### Setelah Restore

1. **Verify data**: Check apakah semua data ter-restore dengan benar

   ```sql
   SELECT COUNT(*) FROM projects;
   SELECT COUNT(*) FROM experiences;
   ```

2. **Test connections**: Pastikan aplikasi bisa connect ke database

3. **Check logs**: Review error log jika ada masalah

## 🔍 Troubleshooting

### Error: Database already exists

```bash
# Drop database terlebih dahulu
dropdb -U postgres portfolio_db

# Atau restore dengan opsi clean
psql -U postgres -d portfolio_db -f backup_portfolio_db.sql --set ON_ERROR_STOP=on
```

### Error: Permission denied

```bash
# Login sebagai postgres user
sudo -u postgres psql

# Atau gunakan superuser lain
psql -U [superuser] -d portfolio_db -f backup_portfolio_db.sql
```

### Error: Password authentication failed

```bash
# Set password via environment variable (Windows PowerShell)
$env:PGPASSWORD="your_password"

# Linux/Mac
export PGPASSWORD="your_password"

# Atau gunakan .pgpass file
```

## 📝 Alternatif: Menggunakan Migration Files

Jika tidak ingin menggunakan backup SQL, Anda bisa rebuild database dari migration files:

```bash
# 1. Schema
psql -U postgres -d portfolio_db -f migrations/001_init_schema.sql

# 2. Sample data (optional)
psql -U postgres -d portfolio_db -f migrations/002_insert_sample_data.sql

# 3. Portfolio data
psql -U postgres -d portfolio_db -f migrations/003_sync_portfolio_data.sql
```

Atau gunakan Go seeder:

```bash
go run cmd/seed/main.go
```

## 🔐 Best Practices

1. **Regular Backups**: Buat backup secara berkala (daily/weekly)
2. **Version Control**: Simpan backup dengan timestamp
   ```bash
   pg_dump -U postgres -d portfolio_db -f backup_$(date +%Y%m%d_%H%M%S).sql
   ```
3. **Store Safely**: Simpan backup di lokasi aman (cloud storage, external drive)
4. **Test Restore**: Periodically test restore process
5. **Document Changes**: Catat perubahan schema atau data penting

## 📚 Resources

- [PostgreSQL Backup Documentation](https://www.postgresql.org/docs/current/backup.html)
- [pg_dump Manual](https://www.postgresql.org/docs/current/app-pgdump.html)
- [pgAdmin Backup Guide](https://www.pgadmin.org/docs/pgadmin4/latest/backup_dialog.html)

---

**Last Updated**: January 6, 2026

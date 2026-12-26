# Changelog

All notable changes to **BersihDisk** are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
Every entry is generated from [Conventional Commit](https://www.conventionalcommits.org/)
subjects by `scripts/changelog.sh` (`make changelog`), newest release first, and
each release is tagged `vX.Y.Z`.

[Riwayat versi Bahasa Indonesia →](#catatan-versi-bahasa-indonesia)

## [1.3.0] - 2026-12-26

### Changed

- plainer punctuation in the window title, interface text and documentation

### Added

- drive scan: measured folders are remembered while you drill around, with a
  Rescan button (`d578183`)
- drive scan: progress percentage and measured size; unreadable folders and
  unexplained used space are reported instead of counting as empty (`d578183`)

### Fixed

- drive scan: results and selections survive switching tabs and folder levels
  (`d578183`)
- sizes are the space files occupy on disk (macOS/Linux), so sparse, compressed
  and not-yet-downloaded cloud files are no longer overcounted (`9f55d4d`)
- no more empty space below pages without an action bar (`5d0688b`)

## [1.2.0] - 2026-12-26

### Changed

- run every package's tests in CI and release (`64cb659`)
- check that Windows junction targets survive (`a46d25e`)
- describe mount protection and cache-only bulk selection (`d74faf1`)
- upgrade Vite to 6 and clear npm audit findings (`8bc2615`)
- note that app-data and sync folders are kept whole (`57463d5`)
- **Requirement:** macOS 12 Monterey or later is now needed (`76fe61c`)
- check the mount table before touching a folder (`63bae1b`)
- use the current screen size field (`986acce`)
- clarify when a network share is scanned (`e961e39`)
- upgrade to Go 1.26 and Wails 2.17 (`76fe61c`)
- regenerate the bindings for folder entry risk (`3e2d926`)
- use an absolute path for the folder child on Windows (`9f76566`)
- list the drive of the folder child path on Windows (`4e2de41`)

### Fixed

- stop on cancel and report only what was removed (`7b5322e`)
- never delete into mounted disks or network shares (`8b326d4`)
- limit bulk selection to regenerable caches (`5c91ceb`)
- show the risk grade the delete is judged by (`911cb91`)
- show macOS bundles instead of launching them (`cc1c538`)
- default every confirmation to Trash (`d87af2d`)
- restore the chosen app icon on launch (`54d0655`)
- keep chart colours when filtered and translate leftover labels (`2d3eeed`)
- recognise project cache folders on Windows (`e9a8cfb`)
- permanently delete read-only folders such as the Go module cache (`bb0fa8a`)
- do not measure volumes mounted on the same device twice (`3ba9b44`)
- stop offering the NuGet settings folder for deletion (`1aa99af`)
- make the JetBrains cache opt-in because it holds Local History (`fbccb63`)
- keep Deno localStorage and KV data (`9587ac4`)
- protect whole app-data and cloud-sync folders (`e03c7ca`)
- keep linked shell profiles and shared PATH lines (`6391ee1`)
- quote typographic apostrophes in PowerShell strings (`3fec719`)
- make the uninstaller delete only its own files (`e7cf707`)
- select files with spaces in their path in Explorer (`25d1d5c`)
- skip mount points where the device is unknown (`d8ed729`)
- leave network shares out unless chosen as a drive (`7f5e42a`)
- do not report a cancelled download as an error (`7b5e078`)
- leave a launcher's own-looking script or picture unticked (`a0a801a`)
- update parent folder sizes after a delete (`6099884`)
- take only the Go and NuGet files out of shared folders (`f1eb292`)
- run Windows uninstallers whose path has spaces but no quotes (`33bf5a9`)
- ask for the risk acknowledgement again when steps change (`fcc9b38`)
- count files as items, report reveal errors and reject unknown settings (`e58d129`)
- close the known gaps left by the second audit (`c2a04eb`)

## [1.1.3] - 2026-10-07

### Changed

- update Indonesian README with layout and content improvements (`000facd`)
- improve disk analysis UI with enhanced sunburst visualization, search filters, and drive overview metrics (`56766c4`)

## [1.1.2] - 2026-10-06

### Added

- restrict analysis and deletion to detected drive mount points (`d941228`)

### Changed

- add UI screenshots and documentation sections to READMEs (`1f5535a`)
- remove trailing spaces from comments (`806b116`)

## [1.1.1] - 2026-10-05

### Added

- add drive space analyzer page with interactive sunburst chart and deletion support (`4ced20e`)

## [1.1.0] - 2026-09-28

### Added

- add comprehensive application uninstaller and safety risk assessment framework (`c3f6c40`)

## [1.0.3] - 2026-09-28

### Added

- add post-delete path re-measurement and enhanced category panel layout options (`3cb2e23`)

## [1.0.2] - 2026-09-28

### Fixed

- quit app on macOS during updates to allow replacing running bundle (`19d7e0f`)

## [1.0.1] - 2026-09-28

### Added

- add smooth menu animations and capitalize app name to BersihDisk (`90fe9eb`)
- support semantic version bumping in Makefile and bump version to 1.0.1 (`ae25ef9`)

### Changed

- update contributing and README files (`de90764`)
- build and release macOS dmg, Windows exe and Linux deb from the same scripts (`29124d3`)
- skip the macOS-only symlinked cache test on Windows (`3686825`)

### Fixed

- run recipes under /bin/sh and source release notes from CHANGELOG (`983d6f4`)
- harden delete, update and scan paths; remember window state; edge-to-edge icon (`b256ab9`)

## [1.0.0] - 2026-09-27

The first public release. This entry is written by hand because it predates the
git history of the repository; every release after it is generated from commits.

### Added

- Two-phase scan engine: a walking *find* phase with a system-folder skip-list,
  then a concurrent *measure* phase, both reporting live progress and supporting
  cancellation
- 24 cleanup categories: Node.js, Go, Rust, Gradle, Maven, C/C++, Python, .NET,
  frontend build cache, Xcode & iOS, Android, Docker & Buildx, Homebrew,
  PHP & Composer, Python package cache, Flutter & Pub, Terraform, NuGet,
  JetBrains, Electron & browser cache, temp & system cache, AI/ML cache,
  Ruby & Gems, emulators & simulators
- Per-platform drive detection with used/free capacity: macOS (`/Volumes`),
  Windows (A:–Z: via WinAPI), Linux (`/proc/mounts`)
- Content filters so generic `build/`, `target/`, `bin/` and `obj/` directories
  only match real artifacts and never source code
- Bulk delete with multi-select, "select all" and "select ≥ 100 MB" shortcuts
- Two delete modes: restorable **Trash** via
  [go-trash](https://github.com/laurent22/go-trash), or **Permanent** behind a
  red double-confirmation modal
- Folder browser that lists any scan result with per-child sizes computed in
  parallel, without double-counting children of a selected folder
- Reveal in Finder / Explorer from result rows and folder children
- In-app updates: GitHub Releases check, changelog display, download with
  progress and speed, SHA-256 verification when a digest is published, and
  handoff of `.dmg`/`.pkg`/`.zip`/`.exe`/`.msi` to the OS
- Bilingual interface (English, Bahasa Indonesia) with runtime switching
- Dark / Light / System themes on neutral matte black, custom accent colour, and
  a runtime app-icon picker (macOS)
- Settings panel with cache clearing, feedback email, privacy policy and terms
- System info and app info views
- `make` toolchain for the whole lifecycle: `dev`, `build`, `build-all`, `test`,
  `check`, `bump`, `release`, `changelog`, `tag`, `publish`
- Unit tests for the rules matchers, drive detection, scanner, deleter, folder
  browser and updater

### Security

- Deletion accepts only explicit paths produced by a scan; the scanner never
  deletes
- Skip-list protects `.Trash`, `$Recycle.Bin`, `System Volume Information`,
  `Windows`, `Program Files`, `Library`, `/usr`, `/etc` and similar locations
- Directory walking does not follow symlinks or cross mount points
- Data-costly categories (AI model weights, emulator images, browser caches,
  temp) are opt-in and show a risk note
- No telemetry, no accounts, no server-side storage; the only network request is
  the public release check

## Catatan versi Bahasa Indonesia

### [1.0.0] - 2026-09-27

Rilis publik pertama. Entri ini ditulis manual karena mendahului riwayat git
repo; rilis setelahnya dibuat otomatis dari commit oleh `make changelog`.

- **Mesin scan dua fase**: fase cari dengan skip-list folder sistem, lalu fase
  ukur secara concurrent, keduanya melaporkan progress dan bisa dibatalkan
- **24 kategori pembersihan**: Node.js, Go, Rust, Gradle, Maven, C/C++, Python,
  .NET, build cache frontend, Xcode & iOS, Android, Docker & Buildx, Homebrew,
  PHP & Composer, cache paket Python, Flutter & Pub, Terraform, NuGet, JetBrains,
  Electron & cache browser, temp & cache sistem, cache AI/ML, Ruby & Gems,
  emulator & simulator
- **Deteksi drive lintas platform** beserta kapasitas terpakai/bebas: macOS
  (`/Volumes`), Windows (A:–Z: via WinAPI), Linux (`/proc/mounts`)
- **Filter konten** sehingga folder generik `build/`, `target/`, `bin/`, `obj/`
  hanya mengenali artefak sungguhan, bukan kode sumber
- **Hapus massal** dengan multi-select dan pintasan "Pilih semua" / "Pilih ≥ 100 MB"
- **Dua mode hapus**: Tempat Sampah yang bisa dipulihkan (go-trash) atau
  Permanen di balik modal konfirmasi ganda
- **Telusuri isi folder** dengan ukuran tiap anak dihitung paralel, tanpa
  menghitung ganda anak dari folder yang terpilih
- **Buka di Finder / Explorer** dari baris hasil maupun anak folder
- **Pembaruan dalam aplikasi**: cek GitHub Releases, catatan rilis, unduhan
  dengan progress + kecepatan, verifikasi SHA-256 bila tersedia, lalu serahkan
  berkas ke OS
- **UI bilingual** (Inggris, Bahasa Indonesia) yang bisa diganti saat berjalan
- **Tema Gelap / Terang / Sistem**, warna aksen kustom, dan pemilih ikon aplikasi
- **Panel Pengaturan** berisi bersihkan cache, email masukan, kebijakan privasi,
  dan syarat & ketentuan
- **Info sistem & info aplikasi**
- **Perkakas `make`** untuk seluruh daur hidup: `dev`, `build`, `build-all`,
  `test`, `check`, `bump`, `release`, `changelog`, `tag`, `publish`
- **Unit test** untuk matcher aturan, deteksi drive, scanner, deleter, browser
  folder, dan updater

**Keamanan:**

- Penghapusan hanya menerima path eksplisit hasil scan; scanner tidak pernah menghapus
- Skip-list melindungi `.Trash`, `$Recycle.Bin`, `System Volume Information`,
  `Windows`, `Program Files`, `Library`, `/usr`, `/etc`, dan sejenisnya
- Walking direktori tidak mengikuti symlink maupun menyeberang mount
- Kategori yang berbiaya unduh ulang atau menghilangkan data bersifat opt-in dan
  menampilkan catatan risiko
- Tanpa telemetri, tanpa akun, tanpa penyimpanan sisi server; satu-satunya
  permintaan jaringan adalah cek rilis publik

[⬆ Kembali ke atas](#changelog) · [English entry](#100---2026-09-27)

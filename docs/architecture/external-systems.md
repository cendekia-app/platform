# External systems in Indonesian school operations

## 1. Purpose and use

Use this reference to identify the official record owner, find the operator's exchange path, and scope the Cendekia feature. Research date is 5 December 2026. Verify the year, jurisdiction and institution type before defining a template or deadline. Versions follow the [roadmap](../ROADMAP.md#releases). Module names are backend owners. Suggested handoffs are proposals.

_Kementerian Pendidikan Dasar dan Menengah_ (Kemendikdasmen, Ministry of Primary and Secondary Education) owns the school-side services after the 2024 split of Kemendikbudristek into separate school, higher education and culture portfolios. _Kementerian Agama_ (Kemenag, Ministry of Religious Affairs) operates Islamic education services. [Perpres 188/2024](https://peraturan.bpk.go.id/Details/306926/perpres-no-188-tahun-2024) · [Perpres 189/2024](https://www.peraturan.go.id/files/perpres-no-189-tahun-2024.pdf) · [Perpres 190/2024](https://peraturan.bpk.go.id/Details/306928/perpres-no-190-tahun-2024) · [Kemenag data governance](https://jdih.kemenag.go.id/yzxkthpo/regulation/2022kmagama083.pdf)

“No public API verified” describes third-party integration access. Before building, obtain a current template or written interface approval. Store Cendekia status separately from transport and official acceptance. Banks and payment partners settle to the school's own account under the [PRD](../../PRD.md).

## 2. Ecosystem context

Arrows include operator-mediated handoffs and exchanges between external systems.

```mermaid
flowchart LR
    G["Guardians and students"] -->|applications, consent, payment references| C["Cendekia"]
    C -->|receipts, balances, report cards| G
    T["Homeroom teachers and treasurers"] -->|attendance, grades, deposit and custody evidence| C
    O["School operator and principal"] -->|approved source files and confirmations| C
    C -->|validation exceptions and submission packs| O
    C -->|authorised unit totals| Y["Foundation board"]
    D["Dapodik"] -->|operator roster and reference data| C
    C -->|readiness checks and operator handoff| D
    V["Verval PD and Dukcapil"] -->|operator-confirmed identity| D
    V -->|operator-confirmed identity| M["EMIS madrasah and pesantren"]
    M -->|operator roster and reference data| C
    C -->|operator correction worksheet| M
    C -->|reviewed semester results| ER["e-Rapor and RDM"]
    D -->|local roster and reference data| ER
    ER -->|approved results where supported| P["SNPMB and PDSS"]
    C -->|grade verification pack| P
    R["Rapor Pendidikan"] -->|indicator download| C
    C -->|budget and procurement evidence| A["ARKAS, SIPLah and e-RKAM"]
    A -->|purchase and realisation records| C
    L["Regional SPMB and Kemenag PMB"] -->|rules and confirmed outcomes| C
    C -->|accepted pupil roster| D
    I["SIPINTAR and PIP"] -->|official award status via operator| C
    B["Banks and payment gateways"] -->|payment events, settlements and statements| C
    C -->|bill references and payment requests| B
    C -->|working papers and submission files| F["Coretax DJP"]
    ID["belajar.id and authorised identity providers"] -->|approved sign-in claims if enabled| C
```

## 3. External systems and ownership

### Dapodik

_Data Pokok Pendidikan_ (Dapodik, basic education data) is Kemendikdasmen's registry for education units (NPSN), _peserta didik_ (pupils, NISN and NIK), _PTK_ (education personnel, NUPTK where issued), _rombongan belajar_ (rombel, learning groups), semester memberships, staff assignments, curriculum and facilities. The operator updates the versioned application, resolves validation and synchronises to the central service. Compare groups by unit, semester and source reference. Permendikdasmen 27/2026 updates school-side data governance and preserves existing technical rules until replaced (arts. 51–52). [Data governance rule](https://peraturan.go.id/files/Permendikdasmen-no-27-tahun-2026.pdf) · [Application guide](https://obj.pauddasmen.id/dapodik/Panduan_Lengkap_Aplikasi_Dapodik_versi_2026.pdf)

Version 2026.b prepared the even semester of 2025/26. Version 2027 opened the odd semester of 2026/27. Operators refresh records each semester. BOSP 2027 eligibility and PIP phase II 2026 each used a 31 August 2026 snapshot. Record cut-offs by programme, cycle and source. The sync itself is distinct from acceptance in the programme snapshot. [Even-semester release](https://bbpmpjateng.kemendikdasmen.go.id/kemendikdasmen-rilis-aplikasi-dapodik-versi-2026-b/) · [Odd-semester opening](https://portaldapo-dev.pauddasmen.id/berita/pemutakhiran-data-pokok-pendidikan-semester-ganjil-tahun-ajaran-20262027-dimulai-melalui-aplikasi-dapodik-versi-2027) · [BOSP cut-off](https://paudpedia.kemendikdasmen.go.id/berita/cut-off-dapodik-31-agustus-2026-operator-paud-diminta-segera-validasi-data-atau-terima-risiko-kehilangan-dana-bosp-2027?do=MzI4My1hOGEyYWQ4OQ&ix=MTEtNzcxNmRkNmE) · [PIP cut-off](https://puslapdik.kemendikdasmen.go.id/jadwal-pengusulan-murid-calon-penerima-pip-fase-ii-2026-telah-ditetapkan/)

**Interface and Cendekia.** The authenticated local service in the e-Rapor guide serves configured school applications. No public national integration API verified. In v0.1.0, `importer` accepts operator-prepared files in Cendekia's format for `org`, `people`, and `roster`. In v0.6.0 (EP-44), `importer` owns confirmed export mappings and readiness checks. Carry version, semester, source date and operator confirmation. [Local connection](https://smk.kemendikdasmen.go.id/storage/Panduan%20Lengkap%20eRapor%20SMK%2020251.pdf)

### Verval PD and NISN

_Verifikasi dan Validasi Peserta Didik_ (Verval PD, pupil verification) is the Kemendikdasmen/Pusdatin operator path for pupil ID errors and mismatches against _Dukcapil_ (civil population registry). A public query supports _Nomor Induk Siswa Nasional_ (NISN, national pupil number). [Verval PD](https://vervalpd.data.kemendikdasmen.go.id/) · [NISN query](https://nisn.data.kemendikdasmen.go.id/) · [Civil data matching](https://pusatinformasi.ult.kemendikdasmen.go.id/hc/id/articles/64498455108249-Tentang-Mekanisme-Pemadanan-Data-Kependudukan)

**Interface and Cendekia.** No public lookup or write API verified. `people` owns local identifiers and operator-confirmed corrections in v0.1.0. Under v0.6.0 EP-44, flag unverified and conflicting records for operator review. Issuance and official edits occur upstream. Validate shape and source independently and never merge by name alone.

### EMIS

Kemenag's [Education Management Information System](https://emis.kemenag.go.id/) covers _madrasah_ (Islamic schools) and EMIS _Pontren_ for _pesantren_ (Islamic boarding schools). It holds institution, learner, group and staff records. EMIS 4.0 GTK took over madrasah staff administration from Simpatika in 2025. NSM identifies the madrasah and NSPP the pesantren, including on a shared campus. Confirmation via _Berita Acara Pendataan_ (BAP, data collection record) matters for BOS Madrasah. [Operator streams](https://labura.kemenag.go.id/layanan-pemutakhiran-data-pada-emis-gtk-emis-4-0-emis-pai-dan-emis-pontren/) · [GTK transition](https://kemenag.go.id/en/nasional/emis-4-0-gtk-madrasah-dirilis-gantikan-simpatika-VPhlG) · [BAP and BOS](https://barsel.kemenag.go.id/berita/data-madrasah-jadi-kunci-bos-2026-kasi-pendis-ingatkan-ketelitian-bap-emis)

**Interface and Cendekia.** No public API or universal file shape verified. `importer` accepts prepared Pilot spreadsheets v0.1.0. For v0.6.0 EP-43, confirm madrasah templates or use an operator worksheet. Match unit, people and placements through `org`, `people` and `roster` and retain source period and BAP reference. Review Pontren scope with `boarding` and `diniyah` v1.0.0.

### Rapor Digital Madrasah

_Rapor Digital Madrasah_ (RDM, digital madrasah report card) is Kemenag's pupil, subject, assessment and report system. KMA 1503/2025 amends KMA 450/2024. Madrasah record _kokurikuler_ (co-curricular learning) in RDM. A madrasah on a pesantren campus uses its own reporting identity. Pontren registration alone establishes no RDM route. [RDM launch](https://kemenag.go.id/nasional/kemenag-luncurkan-rapor-digital-untuk-87000-madrasah-fvlthr) · [Curriculum amendment](https://temanggung.kemenag.go.id/pendidikan-madrasah/kemenag-kab-temanggung-sosialisasikan-kma-1503-tahun-2025/) · [Co-curricular entry](https://bantul.kemenag.go.id/koordinator-kokurikuler-mtsn-6-bantul-bersiap-input-nilai-program-bertani-itu-keren-ke-rdm)

**Interface and Cendekia.** No public submission API verified. `grading` and `academic` own the v0.6.0 EP-41/43 mapping and reviewed export, with a worksheet for operator entry when direct upload is unsupported.

### Rapor Pendidikan

Kemendikdasmen's _Rapor Pendidikan_ (education quality report) uses national assessment and administrative sources to publish unit and regional indicators for _Perencanaan Berbasis Data_ (PBD, data-driven planning). School users can download recommendations. [PSKP overview](https://pskp.kemendikdasmen.go.id/rapor-pendidikan/platform-rapor-pendidikan) · [Download guide](https://bbpmpjateng.kemendikdasmen.go.id/panduan-penggunaan-fitur-rekomendasi-pada-platform-rapor-pendidikan/)

**Interface and Cendekia.** No public integration API verified. `quality` v0.7.0 (EP-50) can use a school-authorised extract. Carry indicator code, reference year, benchmark and release. Link annual activities to indicators at institutional granularity.

### e-Rapor and Kurikulum Merdeka

Kemendikdasmen directorates publish e-Rapor by level. Supported school applications pull local Dapodik reference data and return applicable results. In _Kurikulum Merdeka_ (Merdeka Curriculum), phase-level _Capaian Pembelajaran_ (CP, learning outcomes) inform semester reports with subject results and descriptions of achievement, development needs, and relevant co-curricular, extracurricular and attendance data. PAUD can embed co-curricular progress in narrative CP. Permendikdasmen 13/2025 amends the 2024 rules from 2025/26. Preserve historical _Projek Penguatan Profil Pelajar Pancasila_ (P5, Pancasila student profile projects) alongside the newer _kokurikuler_ reporting and _profil lulusan_ (graduate profile) dimensions. [e-Rapor SMK](https://smk.kemendikdasmen.go.id/p/e-rapor-smk) · [SD e-Rapor](https://ditsd.kemendikdasmen.go.id/hal/e-raport) · [2025 assessment guide](https://repositori.kemendikdasmen.go.id/33290/1/Panduan%20Pembelajaran%20Asesmen.pdf#page=74) · [Curriculum rules](https://kurikulum.kemendikdasmen.go.id/)

**Interface and Cendekia.** No public general API or universal grade format verified. `grading` and `academic` own v0.6.0 EP-39/41 exports, `preschool` owns TK narratives and `roster` supplies term and placement. Freeze the final report, rule, level and subject mapping. The e-Rapor 2025.1 manuals import scores only from the file the school's own installation makes per class and subject, so the operator worksheet stays until a school shares such a file (D42).

### belajar.id

Kemendikdasmen/Pusdatin issues _Akun belajar.id_ (education service accounts) to eligible pupils and staff. Heads and operators distribute or request them. The account holds an identity and role/level-specific domain for participating services. [Account portal](https://belajar.id/) · [Operator FAQ](https://www.belajar.id/faq/index.html)

**Interface and Cendekia.** No public provisioning or directory API verified. `auth` and `access` own v0.1.0 login and membership. Evaluate account linking under v1.0.0 EP-71 only where institution and provider permit it. A domain never grants roles. Exclude downloaded credentials.

### ARKAS and BOSP

Kemendikdasmen's _Aplikasi Rencana Kegiatan dan Anggaran Sekolah_ (ARKAS, school activities and budget app) handles school plans, fund sources, _Buku Kas Umum_ (BKU, general cash book), spending and realisation. Regions use MARKAS and Kemendagri's SIPD. _Bantuan Operasional Satuan Pendidikan_ (BOSP, education unit operational assistance) includes BOS (school operational assistance) and BOP (operational assistance) for preschool and equivalency education. Permendikdasmen 8/2026 governs 2026. Reports are due 31 July for stage I and 31 January of the next year for full-year realisation. [ARKAS guide](https://arkas.kemendikdasmen.go.id/download/arkas4/panduan) · [BOSP 2026 rule](https://peraturan.bpk.go.id/Details/345734/permendikdasmen-no-8-tahun-2026) · [Reporting dates](https://ditsd.kemendikdasmen.go.id/upload/pages/permendikdasmen-8-2026_1770859958.pdf)

**Interface and Cendekia.** Official integrations do not establish a public ERP API. `quality` v0.7.0 owns EP-50 budget mapping and submission packs. `billing` owns invoice evidence from v0.3.0. `accounting` and `consolidation` v0.8.0 add internal rollups. Version fund eligibility and deadlines by fiscal year. Keep submission proof and distinct fund ledgers.

### e-RKAM and BOS Madrasah

Kemenag's _Rencana Kerja dan Anggaran Madrasah berbasis elektronik_ (e-RKAM, electronic madrasah plan and budget) tracks madrasah plans and their realisation. Kemenag reports 2026 integration with state treasury processes for private madrasah BOS disbursement. Source: Kanwil Kemenag DKI Jakarta, _Tahun 2026, Pencairan Dana BOS Madrasah Swasta Integrasikan Sistem e-RKAM dengan Perbendaharaan Negara_.

**Interface and Cendekia.** No public API or shared ARKAS file verified. Proposed manual evidence handoff with `quality` under v0.7.0 EP-50 and internal books in `accounting` v0.8.0. A connector needs separate scope.

### SIPLah

_Sistem Informasi Pengadaan di Sekolah_ (SIPLah, school procurement information system) links schools and suppliers through Kemendikdasmen's marketplace partners. It records purchases, invoices, delivery and evidence. _Halaman Pemetaan Pembelanjaan_ (HPP, spending mapping page) links applicable transactions to the ARKAS plan and bookkeeping. [School procurement rule](https://ditsd.kemendikdasmen.go.id/artikel/detail/pedoman-pengadaan-barangjasa-oleh-satuan-pendidikan) · [ARKAS/SIPLah workflow](https://pusatinformasi.rumahpendidikan.kemendikdasmen.go.id/hc/id/articles/52431233749273-Tentang-Integrasi-ARKAS-SIPLah-dan-Portal-Integrasi-Halaman-Pemetaan-Pembelanjaan)

**Interface and Cendekia.** No public transaction API verified. At v0.7.0, `quality` owns school-side evidence (EP-50) and `billing` owns Cendekia's operator-mediated supplier records. Keep external references, approval and fund identity. Confirm listing and partner terms. Full `procurement` follows v1.0.0.

### SPMB and Kemenag PMB

_Sistem Penerimaan Murid Baru_ (SPMB, new pupil admissions) replaced _Penerimaan Peserta Didik Baru_ (PPDB) under Permendikdasmen 3/2025. Dirjen 0301/C/HK.04.01/2026 guides 2026/27. Routes are _domisili_ (residence), _afirmasi_ (affirmative access), _prestasi_ (achievement) and _mutasi_ (eligible relocation or assignment). Level and local rules govern evidence, quotas and ranking. SD has no achievement track and SMK uses specific selection provisions. Kemenag issues separate PMB guidance for madrasah. [SPMB rule](https://peraturan.go.id/files/Permendikdasmen-no-3-tahun-2025.pdf) · [2026/27 circular](https://bbpmpjabar.kemendikdasmen.go.id/kemendikdasmen-terbitkan-surat-edaran-spmb-2026-2027-ini-ketentuannya/) · [Madrasah PMB](https://sulteng.kemenag.go.id/informasi-penting/m9wv/juknis-penerimaan-murid-baru-madrasah-pmb-tahun-pelajaran-20262027)

**Interface and Cendekia.** No general submission API verified. `admission` v0.4.0 owns inputs, tracks, evidence, decisions and an accepted-roster handoff to `people` and `roster`. Version each profile by cycle, unit type and jurisdiction. Operator transfer to government systems follows v0.6.0 and central admissions with `consolidation` v0.8.0.

### SIPINTAR, PIP and KIP

Kemendikdasmen/Puslapdik administers _Program Indonesia Pintar_ (PIP, education aid) via SIPINTAR. _Kartu Indonesia Pintar_ (KIP, Indonesia Smart Card) is a programme credential. SIPINTAR shows disbursement information and checks by NISN and NIK. Phase II 2026 used Dapodik data at 31 August matched to DTSEN, the national socioeconomic dataset. Nomination, official award, bank activation and receipt are distinct. [SIPINTAR](https://pip.kemendikdasmen.go.id/home_v1) · [2026 procedure](https://puslapdik.kemendikdasmen.go.id/jadwal-pengusulan-murid-calon-penerima-pip-fase-ii-2026-telah-ditetapkan/)

**Interface and Cendekia.** API unverified. `affairs` v0.7.0 (EP-47) records authority, period, confirmed status and minimum evidence using `people` for matching. Keep programme funds separate. Kemenag has a [madrasah aid workflow](https://pipmadrasah.kemenag.go.id/uploads/publikasi/Surat_Edaran_Verval_Data_Penerima_PIP_Tahap_II_Tahun_2023.pdf). Confirm its current procedure.

### SNPMB and PDSS

The national _Seleksi Nasional Penerimaan Mahasiswa Baru_ (SNPMB, university admissions) committee operates _Pangkalan Data Sekolah dan Siswa_ (PDSS, school and pupil database) for achievement-based SNBP admissions. The 2026 workflow uses school NPSN, eligible pupil NISN, curriculum, semester marks and school finalisation. Operators use manual input or supported e-Rapor connections. [2026 manuals](https://www.snpmb.id/unduhan) · [SNBP requirements](https://www.snpmb.id/snbp/informasi-umum)

**Interface and Cendekia.** No public submission API verified. `grading` v1.0.0 (EP-71) provides a proposed review pack from `roster`, `people` and `org` and records official finalisation evidence. University application and selection stay upstream.

### Coretax DJP

_Direktorat Jenderal Pajak_ (DJP, Directorate General of Taxes) operates Coretax DJP for taxpayer records, filings, payments, withholding and invoices. [DJP guides](https://pajak.go.id/en/get-to-know-coretax/tax-services)

**Interface and Cendekia.** No public filing API verified. `quality` and `billing` v0.7.0 own procurement and invoice evidence. `accounting` and `payroll` v0.8.0 own verified tax exports. Keep taxable entity, year, proof and corrections with each submission.

### School-held savings, SimPel and KEJAR

_Tabungan siswa_ (student savings) can mean school custody or an account with a bank. _Simpanan Pelajar_ (SimPel/SimPel iB, conventional or Islamic student bank savings) is OJK's model delivered through participating banks. _Satu Rekening Satu Pelajar_ (KEJAR, one account per pupil) promotes student account ownership. [SimPel model](https://www.ojk.go.id/id/berita-dan-kegiatan/publikasi/Documents/Pages/Upaya-Meningkatkan-Inklusi-Keuangan-Melalui-Pembuatan-Generic-Model-Pembiayaan-Melawan-Rentenir-dan-Simpanan-Pelajar/Generic%20Model%20SimPel%202020.pdf) · [OJK inclusion programme](https://ojk.go.id/id/berita-dan-kegiatan/siaran-pers/Pages/Siaran-Pers-OJK-Perkuat-Sinergi-Dorong-Inklusi-Keuangan-Pelajar.aspx)

**Interface and Cendekia.** No universal bank account API verified. `finance` and `document` v0.2.0 track school custody, per-pupil liabilities and receipts. v0.3.0 supports school bank statement reconciliation. v0.5.0 adds school-custody payout. Bank account opening, deposit-taking and SimPel balance management stay with the bank.

### Banks, virtual accounts, QRIS and gateways

A virtual account (VA) is a bank reference for identifying a payer or bill, depending on the product. BSI documents institutional bill enquiry and payment. A _Bank Pembangunan Daerah_ (BPD, regional development bank) such as bank bjb provides a partner API catalogue. Bank Indonesia's _Standar Nasional Open API Pembayaran_ (SNAP, national open payment API standard) governs relevant payment interfaces. [BSI](https://www.bankbsi.co.id/index.php/produk%26layanan/tipe/bisnis/parent/produk/pembayaran-institusi) · [bank bjb](https://bjbconnect.bankbjb.co.id/product) · [BSI education partnership](https://www.bankbsi.co.id/index.php/news-update/berita/bsi-dan-muhammadiyah-sinergi-bangun-ekosistem-digital-pendidikan-islam-lewat-edumu) · [bjb foundation partnership](https://bankbjb.co.id/news/bank-bjb-dan-ykep-perkuat-sinergi-perluas-pemanfaatan-produk-dan-layanan-perbankan) · [BI SNAP](https://www.bi.go.id/en/layanan/standar/snap/default.aspx)

BI's QRIS table lists education merchant MDR at 0.6%. The merchant bears the MDR. Confirm category and settlement terms with the provider. Dynamic QR can carry transaction-specific references where supported. [BI QRIS and MDR](https://www.bi.go.id/id/fungsi-utama/sistem-pembayaran/ritel/kanal-layanan/qris/default.aspx) · [Gateway example](https://docs.xendit.co/docs/qris)

**Interface and Cendekia.** Commercial API docs are public. Production uses school merchant onboarding and an authorised provider under [BI payment-industry rules](https://www.bi.go.id/id/publikasi/peraturan/pages/pbi_102025.aspx). `finance` v0.3.0 EP-27 reconciles payment events, fees, settlement and bank credit, `importer` owns statement files and `document` owns receipts. Use opaque bill, event, payment and settlement IDs. Handle duplicates, late events, partial and unidentified payments, fees and refunds. [Payment API](https://docs.xendit.co/docs/payments-via-api-overview) · [Webhooks](https://docs.xendit.co/apidocs/set-webhook-url)

### Adjacent school ERP and payment products

These are patterns visible in vendor documentation. Vendor features do not demonstrate government access or require Cendekia to support a competitor's format.

<!-- prettier-ignore -->
| Product and operator | Documented pattern and data | Interface, Cendekia owner and release |
| --- | --- | --- |
| Edulink school management | Bundles student and academic records, administration and school finance in one suite. [Vendor product description](https://edulink.id/school-management-system/) | No public migration API verified. `importer` can map a school-authorised roster extract to the v0.1.0 templates. Academic migrations fit verified field mappings under `academic` and `grading` v0.6.0. |
| Smarteschool | Vendor guide documents a Dapodik-related path within a school ERP. See _Panduan Smarteschool_, p. 223. | Treat this as an operator workflow example. No vendor API or delegated ministry access verified. `importer` owns any v0.1.0 migration file and v0.6.0 government assist. |
| APPSO and InfraDigital SPP Online | School payment products document billed charges, VA or QRIS and payment administration alongside school records. [APPSO payment workflow](https://www.appso.id/fitur/pembayaran-sekolah) · [InfraDigital school billing](https://www.infradigital.io/spp_online) | No cross-vendor reconciliation or migration API verified. At v0.3.0, `finance` can scope an authorised statement or open-invoice migration. Preserve paid bill references and opening balance provenance. |

## 4. Identifiers

Store identifiers as text with leading zeros. Keep internal IDs stable. Verify format and issuer separately. When an authorised match spans units, preserve each enrolment, permission and liability.

<!-- prettier-ignore -->
| Identifier and issuer | Format and checks | Personal data | Cendekia representation |
| --- | --- | --- | --- |
| **NPSN**, _Nomor Pokok Satuan Pendidikan Nasional_ (national education unit number), Kemendikdasmen/Pusdatin | Eight uppercase letters or digits. Check the unit and its type against the registry. [Reference registry](https://referensi.data.kemendikdasmen.go.id/satpen/cari) | Unit ID is institutional. | `org` uses an optional unique text value in 0004. `people` can use origin NPSN for transfers in 0007. Preserve history if an official unit changes. |
| **NSM**, _Nomor Statistik Madrasah_ (madrasah statistics number), Kemenag | Twelve digits per 0004. Verify the madrasah's Kemenag record. [Kemenag master-data guidance](https://jdih.kemenag.go.id/yzxkthpo/regulation/2022kmagama083.pdf) | Institutional. | `org` uses an optional unique textual NSM in 0004. Store it alongside a known NPSN. Keep the namespace explicit in imports. |
| **NSPP**, _Nomor Statistik Pondok Pesantren_ (pesantren statistics number), Kemenag | Numeric strings appear in Kemenag records. Check the assigned number against the Kemenag registration or certificate. Confirm length with the issuer. [Pesantren registration rule](https://peraturan.bpk.go.id/Download/243115/PMA_No._30_tahun_2020.pdf) | Institutional. | Proposed separate `org` field v1.0.0. Store issued text and verification evidence. |
| **NISN**, _Nomor Induk Siswa Nasional_ (national pupil number), Kemendikdasmen/Pusdatin | Ten decimal digits. Check syntax and verify identity separately with the official reference or Verval PD. [Dapodik technical instruction](https://bpmpkalteng.kemendikdasmen.go.id/wp-content/uploads/kepmendikbud-303-m-2022-juknis-dapodik.pdf) · [NISN lookup](https://nisn.data.kemendikdasmen.go.id/) | Personal, and specific personal data when it identifies a child under UU PDP. | `people` 0007 stores optional text, unique per unit. Mask or omit by purpose and send conflicts to the operator. |
| **NIK**, _Nomor Induk Kependudukan_ (population identity number), Dukcapil | Sixteen digits encoding registration area, birth date and sequence. Resolve mismatches against the civil record. [PP 40/2019](https://peraturan.bpk.go.id/Download/99816/PP%20Nomor%2040%20Tahun%202019.pdf) · [Dukcapil format guidance](https://dukcapil.klaten.go.id/arti-16-digit-nomor-induk-kependudukan-nik) | Personal. Protect children's NIK and restrict adult NIK as well. | Optional `people` identifiers in 0007. Use scope-limited lookup and masked disclosure. Staff matching uses a digest. Protect student storage. |
| **NUPTK**, _Nomor Unik Pendidik dan Tenaga Kependidikan_ (unique educator and staff number), Kemendikdasmen/Pusdatin | Sixteen digits. Verify with the authority and allow absent values. [Dapodik technical reference](https://bpmpkalteng.kemendikdasmen.go.id/wp-content/uploads/kepmendikbud-303-m-2022-juknis-dapodik.pdf) | Personal. | `people` optional staff text with foundation uniqueness in 0007. Store alongside NIP where applicable. |
| **NIP**, _Nomor Identitas Pegawai Negeri Sipil_ (civil servant employee number), BKN | Eighteen digits. Verify the BKN civil service record. [BKN Regulation 22/2007, article 3](https://peraturan.bpk.go.id/Download/250999/Perka%20BKN%20Nomor%2022%20Tahun%202007.pdf#page=4) | Personal. | Optional staff identifier in `people`. `org` has a separate role/signatory display field in 0004. Avoid copying it to receipts by default. |
| **NKK / No. KK**, _Nomor Kartu Keluarga_ (family card number), Dukcapil | Sixteen digits. Validate format and verify against the card for a defined purpose. It identifies a household. [Dukcapil format guidance](https://dukcapil.klaten.go.id/arti-16-digit-nomor-kartu-keluarga) · [PP 40/2019](https://peraturan.bpk.go.id/Download/99816/PP%20Nomor%2040%20Tahun%202019.pdf) | Personal household data. Treat the associated child record accordingly. | `admission` v0.4.0 may keep limited, expiring SPMB evidence. Exclude from the Pilot roster. |
| **Dapodik IDs**, source keys assigned within Dapodik | Entity-specific keys. Preserve opaque text, even when a particular source uses UUID-shaped values, and check scope and referential integrity for the supplying version. No public stable key contract was verified for every entity. [Dapodik application guide](https://obj.pauddasmen.id/dapodik/Panduan_Lengkap_Aplikasi_Dapodik_versi_2026.pdf) · [Local web service guide](https://smk.kemendikdasmen.go.id/storage/Panduan%20Lengkap%20eRapor%20SMK%2020251.pdf) | Pupil and staff keys can identify people in context. School keys are institutional. | `importer` v0.6.0 keeps a scoped mapping with source system, entity, unit and period where required. Use the existing `people`, `roster` or `org` ID as the target key. |
| **NIS**, _Nomor Induk Siswa_ (school pupil number), school | Local series. The 0007 rule allows 1–20 characters and verifies uniqueness within the unit. [Cendekia school records](../specs/0007-school-structure-and-people.md#students-people) | Personal. | Optional unit-scoped text in `people`. |

## 5. Regulations and required spec coverage

Assign obligations by workflow to the school, foundation or platform.

<!-- prettier-ignore -->
| Rule or authority | What Cendekia must support | Specs or roadmap scope |
| --- | --- | --- |
| **UU 27/2022 PDP, arts. 4, 20, 25, 34, 46, 53–54, 56**. Children's data is specific personal data. Art. 25 requires parent or guardian consent and special processing. Art. 53 requires a protection officer or function for public services and qualifying large-scale monitoring or specific-data or criminal-data processing. [Official law](https://peraturan.bpk.go.id/Download/224884/UU_Nomor_27_Tahun_2022.pdf) | Record purpose, controller/processor, authority over the child, notice, decision and withdrawal. Assess high-risk processing and document DPO applicability and rights handling. | 0002, 0003, 0005, 0007–0009, 0015–0016, 0026. EP-30 and sensitive modules. |
| **PDP breach notice, art. 46**. Art. 46 requires written notice to affected subjects and the statutory institution within 3 × 24 hours, with exposure details and mitigation. Certain cases require public notice. [Official law](https://peraturan.bpk.go.id/Download/224884/UU_Nomor_27_Tahun_2022.pdf) | Record the start, mandatory recipients, delivery and escalation. Keep the 24-hour processor-to-foundation target separate. | 0002/FR-030 and FR-031, 0009/FR-027–029 and incident data, 0015 incident delivery. |
| **PP 71/2019 arts. 20–21 and PDP art. 56**. Public-scope systems generally process and store in Indonesia with limited exceptions. Private-scope systems may process abroad subject to oversight and authorised access. Art. 56 sequences equivalent protection, binding safeguards, then consent if neither prior condition holds. [PP 71/2019](https://peraturan.bpk.go.id/Download/112816/PP%20Nomor%2071%20Tahun%202019.pdf) · [PDP transfer rules](https://peraturan.bpk.go.id/Download/224884/UU_Nomor_27_Tahun_2022.pdf) · [Public-scope rules](https://peraturan.bpk.go.id/Details/317335/permenkomdigi-no-5-tahun-2025) | Classify deployments and public commissioning. Document Singapore and other overseas routes and safeguards, include vendors and evidence transfer decisions. | 0002 Operations and Data, 0009 Privacy and Data, 0016 activation gate. |
| **Private-scope PSE registration**. PP 71/2019 and Permenkominfo 5/2020 as amended by 10/2021 cover registration of qualifying _Penyelenggara Sistem Elektronik_ (PSE, electronic system operators). [Private PSE regulation](https://jdih.komdigi.go.id/index.php/produk_hukum/view/id/759/t/peraturan%2Bmenteri%2Bkomunikasi%2Bdan%2Binformatika%2Bnomor%2B5%2Btahun%2B2020) · [2021 amendment](https://www.peraturan.go.id/files/bn544-2021.pdf) · [Komdigi registration portal](https://pse.komdigi.go.id/umum/pemberitahuan-pelindungan-data-pribadi) | Record classification and responsible party. Complete and record required registration before operations and update when services change. | 0002 Operations baseline and 0016 Onboarding. |
| **Child-facing electronic systems**. PP 17/2025 and Permenkomdigi 9/2026 set age and product-risk safeguards. [PP 17/2025](https://peraturan.go.id/files/pp-no-17-tahun-2025.pdf) · [Permenkomdigi 9/2026](https://jdih.komdigi.go.id/produk_hukum/katalog/1007) | Distinguish adult access to pupil records from direct child access. Assess the product and document applicable age assurance and parental safeguards. | 0003, 0009, 0026 where applicable, v0.4.0 parent app, v0.7.0 learning and exam flows. |
| **School financing and committee collections**. UU 20/2003 art. 34, PP 48/2008 as amended, Permendikbud 44/2012 and MK 3/PUU-XXII/2024 frame free basic education. The 2025 ruling covers community-run basic education, subject to qualification and funding. Under Permendikbud 75/2016 arts. 10 and 12, committees can raise aid and voluntary donations and are barred from levies. [Education law](https://jdih.kemenkeu.go.id/api/download/fulltext/2003/20TAHUN2003UU.htm) · [Funding regulation](https://jdih.kemenkeu.go.id/api/download/fullText/2008/48TAHUN2008PP.htm) · [2022 amendment](https://www.peraturan.go.id/files/pp18-2022.pdf) · [Basic education levy rule](https://disdikbud.batangkab.go.id/lamp/info/20231015212458-14-0-Permendikbud442012_ttg_Pungutan_dan_Sumbangan_Biaya_Pendidikan_pada_Dikdas.pdf) · [MK ruling synopsis](https://www.mkri.id/public/content/persidangan/sinopsis/ikhtisar_3727_2612_Ikhtisar%203PUU2024%20%28ACC%20PM%20III%29.pdf) · [Committee rule](https://www.peraturan.go.id/files/bn2101-2016.pdf) | Default public basic education to no mandated tuition. For private or _yayasan_ (foundation) units, check funding, level and local rules for _SPP_ (recurring fee), _uang pangkal_ (entry fee) and _daftar ulang_ (re-enrolment). Separate fees, voluntary donations, relief and savings. Record committee approval and account. | 0001 Regional check, 0010 Policy, 0013 Purpose and approval, 0016 activation, EP-26 fees and EP-71 committee. |
| **BOSP, procurement and admissions**. Apply the rule for the fiscal year or intake cycle and jurisdiction. [BOSP 8/2026](https://peraturan.bpk.go.id/Details/345734/permendikdasmen-no-8-tahun-2026) · [Procurement 18/2022](https://ditsd.kemendikdasmen.go.id/artikel/detail/pedoman-pengadaan-barangjasa-oleh-satuan-pendidikan) · [SPMB 3/2025](https://peraturan.go.id/files/Permendikdasmen-no-3-tahun-2025.pdf) | Version eligibility, evidence and reporting dates. Save the official acceptance reference. | 0004, 0008, EP-30 admissions, EP-50 quality. |
| **Yayasan tax and retention**. Foundations can be corporate taxpayers. PMK 68/2020 provides conditional relief for eligible non-profit education surplus with qualifying reuse within four years. KUP art. 28(11) requires ten years in Indonesia for covered records. UU 8/1997 art. 11 applies ten years from fiscal year end to specified company financial records. [PMK 68/2020](https://jdih.kemenkeu.go.id/dok/68-pmk-03-2020/overview) · [KUP art. 28](https://pajak.go.id/id/peraturan/v10JFEXwl0) · [Company documents law](https://jdih.kemenkeu.go.id/dok/uu-8-tahun-1997/view) | Separate legal and tax entities. Retain books, original proof and filings apart from downloads. Verify applicable relief, withholding and records location. | 0002 Data, 0009 Data, 0011–0014 ledger and proof, EP-25 billing, EP-50 Coretax, EP-56/57/60. |
| **Receipts and stamp duty**. UU 10/2020 covers specified physical or electronic evidence of receipt or settlement above Rp5 million, subject to exceptions. [Stamp duty law](https://peraturan.bpk.go.id/Download/141992/UU%20Nomor%2010%20Tahun%202020.pdf) | Issue stable _kuitansi_ (receipts) with unit, number, date, payer, purpose, amount and issuer. Link corrections and record stamp status where applicable. Keep provider confirmation and tax invoice distinct. | 0001 FR-016–017, 0010 Document numbering, 0013 FR-024, 0029 FR-011, EP-26/27. |
| **School records**. UU 43/2009 and PP 28/2012 set archival rules, including _Jadwal Retensi Arsip_ (JRA, records retention schedule) for covered organisations. [UU 43/2009](https://www.peraturan.go.id/files/uu43-2009.pdf) · [PP 28/2012](https://peraturan.go.id/id/pp-no-28-tahun-2012) | Classify registers, marks, diplomas, consent, receipts and tax files. Record custodian, retention trigger, hold and disposal or transfer. | 0002, 0008–0009, 0011–0014, EP-34 exit and EP-48 administration. |
| **Accessibility**. UU 8/2016 and PP 13/2020 address reasonable education accommodations. WCAG 2.2 AA is Cendekia's roadmap standard. [Disability law](https://peraturan.go.id/id/uu-no-8-tahun-2016) · [PP 13/2020](https://peraturan.bpk.go.id/Download/123381/PP%20Nomor%2013%20Tahun%202020.pdf) · [WCAG 2.2](https://www.w3.org/TR/WCAG22/) | Verify keyboard, readable status, screen reader labels and accessibility of admissions, payment and reports. Provide accessible companion views for required print layouts. | 0002, 0003, 0008, 0012, 0014, 0026, 0029 and EP-30/65. |

## 6. Field practices the specs must model

- **Daily cash.** The Pilot's _wali kelas_ (homeroom teacher) records each pupil's deposit, issues proof and hands cash to the _bendahara_ (treasurer). Trace teacher, teller, safe and bank independently. A disputed count, delayed handover or shortage has its own evidence, posting date and reviewer. Verify who can authorise a staff receivable. [PRD](../../PRD.md) · [0012 custody](../specs/0012-cash-custody-and-daily-close.md#requirements)
- **Proof and liabilities.** A pupil receipt, handover acknowledgement and bank slip evidence different actions. Keep liability, custody asset, purpose payable and school income separate. Distinguish a specific guardian debit approval, legal authority over a pupil and data processing consent. A payout left unclaimed stays traceable by pupil, origin unit and amount. [0013 deductions](../specs/0013-deductions-approval-and-withdrawals.md#requirements) · [0029 payout](../specs/0029-savings-payout.md#requirements)
- **Shared foundation, separate units.** A _yayasan_ (foundation) may run TK (kindergarten), SD, SMP, SMA, SMK (primary, junior secondary, senior secondary and vocational), MI, MTs, MA (Islamic primary, junior and senior secondary), and pesantren. The Pilot has TK, MI and MTs. Shared staff, guardians and bank arrangements require separate unit books, registry IDs and official returns. Board totals must show included units, time coverage and unclosed periods. [PRD](../../PRD.md) · [EMIS streams](https://labura.kemenag.go.id/layanan-pemutakhiran-data-pada-emis-gtk-emis-4-0-emis-pai-dan-emis-pontren/)
- **Calendars.** The common _tahun ajaran_ (school year) runs July–June, with _semester ganjil_ (odd semester) roughly July–December and _semester genap_ (even semester) January–June. Use local dates for actual sessions and holidays. Track fiscal year, intake round, payout dates and programme snapshots independently. [West Java 2026/27 calendar](https://disdikkbb.org/jawa-barat-tetapkan-pedoman-dan-kalender-pendidikan-tahun-ajaran-2026-2027/) · [Cendekia roadmap anchors](../ROADMAP.md#school-calendar-anchors)

## 7. Gaps against current specs

The first ten findings apply to Pilot drafts. Each refers to the current Requirements or Data section.

<!-- prettier-ignore -->
| Priority and spec section | Current text and proposed change |
| --- | --- |
| 1. [0009 Audit and privacy, Privacy notice and consent / Data](../specs/0009-audit-and-privacy.md#privacy-notice-and-consent), [0007 School structure and people, Guardians](../specs/0007-school-structure-and-people.md#guardians-people) | FR-019–020 and `consent_decision` key a decision to guardian, unit and purpose. Two children can share a guardian. Add the covered child, verified authority and its validity period, and define the effect of withdrawal or expired authority. A primary contact or valid PIN alone is insufficient. See PDP art. 25 in §5. |
| 2. [0009 Audit and privacy, Breach notice](../specs/0009-audit-and-privacy.md#breach-notice), [0002 Core platform, Operations baseline](../specs/0002-core-platform-for-the-pilot.md#operations-baseline-ep-10) | FR-027 fixes a foundation notice at 24 hours, while FR-029 depends on console staff adding statutory recipients and entering a due time. Require the art. 46 recipient set, the 3 × 24-hour clock, written notice content and delivery evidence. Retain the separate processor escalation. |
| 3. [0002 Core platform, Operations baseline and Data](../specs/0002-core-platform-for-the-pilot.md#operations-baseline-ep-10), [0016 Pilot onboarding, Onboarding](../specs/0016-pilot-onboarding-and-proof.md#onboarding-ep-19) | Infrastructure and activation requirements describe technical readiness and savings proof. Add deployment classification, PSE registration evidence where applicable, destination/subprocessor inventory and art. 56 transfer basis for Singapore and other overseas routes. Identify the party responsible for the DPO determination. |
| 4. [0009 Audit and privacy, Audit trail / Data](../specs/0009-audit-and-privacy.md#audit-trail) | FR-001 calls for old/new values, FR-005 redacts secret credentials, and `audit.entry.changes` is append-only. Add field-level allowlisting and redaction for non-credential personal data such as NIK, contact details and photos. Record that the field changed without copying values into immutable history. |
| 5. [0008 Import and export, Error report](../specs/0008-import-and-export.md#error-report) | FR-016 masks IDs in preview and FR-035 masks exported NIK. FR-024 returns all original cells from error rows. Require masked error downloads by default, limit to necessary cells and define authority and audit for any exception. Short link lifetime alone leaves the copied file exposed. |
| 6. [0007 School structure and people, Students / Data](../specs/0007-school-structure-and-people.md#students-people) | FR-023 checks syntax and FR-037 masks NIK in access, but `student.nik` is plain text in Data. Define protected NIK storage and operator verification provenance. Keep incomplete or conflicting NISN/NIK pending review. Verify at intake without turning a well-formed identifier into a verified match. |
| 7. [0001 Student savings, Requirements and Data](../specs/0001-student-savings.md#requirements), [0016 Pilot onboarding, Onboarding](../specs/0016-pilot-onboarding-and-proof.md#onboarding-ep-19) | 0001 FR-022–023 store and enforce a regional check. 0016 FR-004/006 only require that one exists. Require the current eligible outcome, jurisdiction, cited authority and scope, a recheck trigger, and a refusal for an unresolved or prohibited case in activation and writes. Align the activation evidence with entitlement's existing guard. |
| 8. [0008 Import and export, Templates and upload / Data](../specs/0008-import-and-export.md#templates-and-upload) | FR-002 and Data record source as `client_submission` or `correction` plus a target semester. Preserve the operator-prepared workbook path and separately record source system or school workbook, source unit, extraction date and template revision. Keep minimal provenance after the uploaded file expires. |
| 9. [0011 Ledger engine, Data](../specs/0011-ledger-engine.md#data), [0014 Savings reports, Requirements](../specs/0014-savings-reports-and-reconciliation.md#requirements), [0009 Audit and privacy, Data](../specs/0009-audit-and-privacy.md#data) | 0014 FR-014 deletes report files at seven days and 0011 defines an append-only journal. Add a class-based retention and export schedule for durable financial evidence, signed source records, privacy proof and expired downloads. Cover legal holds, offboarding and applicable KUP retention and location. |
| 10. [0014 Savings reports and reconciliation, Requirements](../specs/0014-savings-reports-and-reconciliation.md#requirements) | FR-004 returns permitted unit rows and totals. FR-007 reconciles one unit against its latest locked date. Foundation rollups should show a common requested as-of date, each unit's actual lock date and omitted or incomplete units, to distinguish a partial rollup from consolidated custody proof. |
| Later. [0026 Digital cards, Photos / Cross-cutting / Data](../specs/0026-digital-cards.md#photos) | FR-013–014 validate and remove the person photo and FR-022 audits reads. Add the permitted purpose, applicable child consent and retention for photo originals and rendered print files, including what removal does to outstanding download links and printed cards. |
| Later. [0029 Savings payout, Requirements](../specs/0029-savings-payout.md#requirements) | FR-026 permits event-driven closure when entitlement lapses while freezing writes. Define a permitted recovery or exit workflow so an unpaid liability (including unclaimed lines and positive balances in closure) can be paid by the school with proof when access lapses. Preserve school ownership and audit. |

Carry §3 into the future EP-30, EP-41/43/44, EP-47/50 and EP-71 specs.

## 8. Sources and open verification

- School registries and identity. [Kemendikdasmen Dapodik](https://dapo.kemendikdasmen.go.id/) · [Education reference registry](https://referensi.data.kemendikdasmen.go.id/) · [Kemenag EMIS](https://emis.kemenag.go.id/) · [belajar.id](https://belajar.id/)
- Regulatory texts and programme guidance. [National legislation directory](https://peraturan.go.id/) · [Kemendikdasmen JDIH](https://jdih.kemendikdasmen.go.id/) · [Kemenag JDIH](https://jdih.kemenag.go.id/) · [Komdigi JDIH](https://jdih.komdigi.go.id/)
- Money. [Bank Indonesia QRIS](https://www.bi.go.id/id/fungsi-utama/sistem-pembayaran/ritel/kanal-layanan/qris/default.aspx) · [OJK inclusion and SimPel publications](https://www.ojk.go.id/id/berita-dan-kegiatan/publikasi/Pages/Upaya-Meningkatkan-Inklusi-Keuangan-Melalui-Pembuatan-Generic-Model-Pembiayaan-Melawan-Rentenir-dan-Simpanan-Pelajar.aspx) · [DJP Coretax](https://pajak.go.id/en/get-to-know-coretax/tax-services)
- Open verification. Confirm third-party interfaces and accepted templates with each owner, stable internal Dapodik ID formats and NSPP validation with issuer samples, the relevant region's policy before launching school-held savings, the proper PDP notice recipient and applicable archival schedule per operator. Billing arrangements and the current public financing response to the MK ruling depend on the unit. Use the next cycle's published cut-offs, BOSP rules and manuals for implementation.

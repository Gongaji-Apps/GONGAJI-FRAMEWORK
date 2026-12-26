// Package surat merender surel HTML bermerek yang seragam lintas service
// GoNgaji — beserta versi text/plain untuk multipart.
//
// Kerangkanya "Sampul Indigo" (keputusan pemilik produk 1 Des 2026):
//
//   - SAMPUL berwarna Merek.WarnaPekat (bisa berpola lewat Merek.PolaURL):
//     logo + wordmark, eyebrow status (huruf kapital, warnanya ikut Nada),
//     judul besar, garis aksen pendek, SOROTAN (fakta utama yang besar: jadwal,
//     nominal, nilai — atau Kode monospace) + keterangannya, lalu tombol CTA
//     beraksen DI DALAM sampul.
//   - BADAN putih: sapaan bernama, paragraf, tabel rincian label/nilai, langkah
//     bernomor ("yang terjadi selanjutnya"), tautan mentah cadangan tombol,
//     kotak bantuan sekunder, dan catatan bergaris atas.
//   - KAKI: alasan menerima + "Atur notifikasi" (bila ada), "surel otomatis",
//     Tanya Jawab, hak cipta.
//
// Satu kerangka untuk SEMUA tipe notifikasi: bagian yang kosong tidak
// dirender, jadi pemanggil lama (tanpa Sorotan) tetap jalan apa adanya.
//
// HTML surel bukan HTML web: klien surel (terutama Outlook & Gmail) memangkas
// <style>, mengabaikan flex/grid, dan memblokir JavaScript sepenuhnya. Karena
// itu cetakannya tabel role=presentation + CSS inline, lebar 600px, tumpukan
// font sistem, tombol "antipeluru" (<td> berwarna + <a>), dan "interaktif"
// dalam surel berarti tombol tautan — bukan skrip. Satu-satunya <style> berisi
// dua lapisan opsional: (1) ponsel ≤480px — sisi lebih sempit, judul lebih
// kecil, tombol selebar kartu; (2) mode gelap — gaya inline tetap palet terang
// yang lengkap, sedangkan klien yang menghormati prefers-color-scheme (Apple
// Mail, Outlook.com) menimpanya lewat kelas sb-*. Klien yang membuang <style>
// tetap mendapat surel desktop terang yang utuh. Outlook desktop (mesin Word) tak
// mengenal max-width dan jatuh ke Times New Roman bila huruf pertama tumpukannya tak
// dikenal; keduanya ditangani lewat komentar bersyarat [if mso] yang tak dibaca klien lain.
//
// Pola sampul adalah GAMBAR PNG ber-hosting (bukan SVG — Gmail & Outlook tidak
// merendernya), dipasang tiga lapis: atribut background= dan bgcolor= pada
// <td> (klien lama), lalu background-color + background-image di CSS inline.
// Klien yang memblokir gambar tetap menampilkan warna pekat polos; seluruh
// teks sampul putih di atas warna itu, jadi tetap terbaca.
//
// Bahasa: satu surel = satu bahasa (Surat.Bahasa, "id" bawaan atau "en").
// Kerangka (tautan cadangan, kaki, judul langkah) diterjemahkan di sini;
// konten (Judul, Teks, Rincian, ...) tetap tanggung jawab pemanggil.
//
// Identitas merek adalah parameter (bukan konstanta) supaya beberapa produk
// pada satu akun pengirim bisa berbagi struktur tanpa berbagi warna/nama.
// Package ini tidak membaca env — service pemanggil yang memutuskan mereknya.
//
// Contoh:
//
//	m := surat.GoNgaji("https://learning.gongaji.id")
//	s := surat.Surat{
//		Judul:      "Termin 2 jatuh tempo",
//		Sapaan:     surat.SapaanSalam("Budi"),
//		Status:     "Menunggu pembayaran",
//		Nada:       surat.NadaTunggu,
//		Sorotan:    "Rp450.000",
//		SorotanKet: "Jatuh tempo Jumat, 28 Agustus 2026",
//		Teks:       "Termin 2 untuk kelas Pemula 1 jatuh tempo pekan ini.",
//		Rincian:    []surat.Baris{{Label: "Kelas", Nilai: "Pemula 1"}},
//		CTALabel:   "Bayar Tagihan",
//		CTAURL:     "https://learning.gongaji.id/tagihan",
//	}
//	msg := mailer.Message{To: []string{to}, Subject: s.Judul,
//		HTMLBody: s.HTML(m), TextBody: s.TeksPolosUntuk(m)}
package surat

import (
	"html"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Bahasa yang didukung kerangka surel. Nilai lain jatuh ke ID.
const (
	ID = "id"
	EN = "en"
)

// NormalisasiBahasa memetakan nilai bebas ("en", "EN-us", "", "fr") ke bahasa
// yang didukung; apa pun selain Inggris menjadi ID.
func NormalisasiBahasa(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == EN || strings.HasPrefix(v, EN+"-") || strings.HasPrefix(v, EN+"_") {
		return EN
	}
	return ID
}

// Nada menentukan warna eyebrow status di sampul. Warna bukan satu-satunya
// pembawa makna — teks Status selalu tercetak.
type Nada string

const (
	NadaInfo   Nada = "info"   // aksen merek (emas Go Ngaji): informasi netral (bawaan)
	NadaTunggu Nada = "tunggu" // kuning: sedang diproses/menunggu
	NadaSukses Nada = "sukses" // hijau: diterima/berhasil
	NadaGagal  Nada = "gagal"  // merah: ditolak/dibatalkan
)

// Baris adalah satu baris tabel rincian (label kiri redup, nilai kanan tebal).
type Baris struct {
	Label string
	Nilai string
}

// Merek adalah identitas visual pengirim: nama, logo, warna, dan tautan kaki.
// Nol value TIDAK siap pakai — bangun lewat GoNgaji() atau isi lengkap sendiri.
type Merek struct {
	Nama string // wordmark di sampul + kaki, mis. "Go Ngaji"

	// Tagline (mis. "Belajar Ngaji") TIDAK lagi dirender sejak kerangka Sampul
	// (v0.0.71: sampul hanya logo + wordmark); bidangnya dipertahankan supaya
	// pemanggil lama tetap terkompilasi.
	Tagline string

	// LogoURL (opsional) = URL absolut PNG yang di-host publik, tampil 26x26 di
	// kiri wordmark. PNG, bukan SVG: Gmail & Outlook tidak merender SVG. Varian
	// putih karena latarnya sampul WarnaPekat. Kosong = wordmark teks saja.
	LogoURL string

	WarnaPrimer string // tautan + angka langkah di badan, mis. "#5145b9"
	WarnaPekat  string // latar sampul, mis. "#3f3596"
	WarnaAksen  string // tombol CTA + garis pendek + eyebrow NadaInfo, mis. "#ffc748"

	// SampulCerah = WarnaPekat justru warna CERAH (mis. biru Qursus #10a8e5, putih
	// hanya 2,7:1 di atasnya). Teks kecil di sampul lalu memakai putih penuh dan
	// eyebrow warna pucat, angka langkah memakai WarnaPrimer, dan mode gelap memakai
	// palet biru. Kosong = palet indigo Go Ngaji.
	SampulCerah bool

	// PolaURL (opsional) = URL absolut PNG pola sampul yang diulang (tile).
	// Disajikan sebagai petak 20x20 CSS px (background-size), jadi sediakan PNG
	// 40x40 (2x) supaya tajam di layar retina. Kosong = sampul polos. URL yang
	// memuat spasi, kutip, kurung, atau garis miring terbalik diabaikan (tak
	// aman di dalam url() CSS inline) — sampul jatuh ke warna polos.
	PolaURL string

	// BasisURL menautkan wordmark di kaki surel; TautanBantuan (opsional)
	// menambah tautan "Butuh bantuan? Tanya Jawab" dan TautanBantuanEN
	// menggantikannya untuk surel berbahasa Inggris (kosong = pakai
	// TautanBantuan).
	BasisURL        string
	TautanBantuan   string
	TautanBantuanEN string

	// TautanPengaturan (opsional) menambah tautan "Atur notifikasi" di kaki,
	// sesudah kalimat alasan. Hanya isi bila halaman pengaturan notifikasi
	// benar-benar ada DAN relevan untuk penerimanya.
	TautanPengaturan string
}

// GoNgaji memulangkan merek bawaan Go Ngaji (indigo + emas, palet web santri).
// basisURL = asal web publik produk; tautan bantuannya <basisURL>/faq (dan
// <basisURL>/en/faq untuk surel Inggris), logonya logogram putih
// <basisURL>/logogram-gongaji-white.png, dan pola sampulnya "Titik Harakat"
// <basisURL>/surel/pola-titik-harakat.png — keduanya disajikan web santri.
// TautanPengaturan sengaja tidak diisi: relevansinya bergantung penerima.
func GoNgaji(basisURL string) Merek {
	basisURL = strings.TrimRight(strings.TrimSpace(basisURL), "/")
	m := Merek{
		Nama:        "Go Ngaji",
		Tagline:     "Belajar Ngaji",
		WarnaPrimer: "#5145b9",
		WarnaPekat:  "#3f3596",
		WarnaAksen:  "#ffc748",
		BasisURL:    basisURL,
	}
	if basisURL != "" {
		m.LogoURL = basisURL + "/logogram-gongaji-white.png"
		m.PolaURL = basisURL + "/surel/pola-titik-harakat.png"
		m.TautanBantuan = basisURL + "/faq"
		m.TautanBantuanEN = basisURL + "/en/faq"
	}
	return m
}

// Qursus memulangkan merek web Qursus (biru cerah #10a8e5 + teks putih, aksen emas —
// tema `qursus` di @gongaji/ui, keputusan pemilik 23 Des 2026). Nama, logo, pola, dan
// tautannya sama dengan GoNgaji: yang berbeda hanya warnanya. WarnaPrimer dipakai untuk
// TEKS tautan, jadi nilainya versi tua #0371a1 (5,4:1 di putih).
func Qursus(basisURL string) Merek {
	m := GoNgaji(basisURL)
	m.WarnaPrimer = "#0371a1"
	m.WarnaPekat = "#10a8e5"
	m.SampulCerah = true
	return m
}

// SapaanSalam merangkai sapaan bernama khas Go Ngaji ("Assalamu’alaikum Budi,").
// Nama kosong tetap menghasilkan salam tanpa nama. Dipakai untuk kedua bahasa —
// salamnya memang tidak diterjemahkan.
func SapaanSalam(nama string) string {
	nama = strings.Join(strings.Fields(nama), " ")
	if nama == "" {
		return "Assalamu’alaikum,"
	}
	return "Assalamu’alaikum " + nama + ","
}

// Surat adalah konten satu surel. Semua bidang opsional kecuali Judul; bagian
// yang kosong tidak dirender. Semua teks di-escape — pemanggil TIDAK perlu (dan
// tidak boleh) menyisipkan HTML kecuali lewat ParagrafHTML.
type Surat struct {
	// Bahasa kerangka surel: ID (bawaan) atau EN. Lihat NormalisasiBahasa.
	Bahasa string

	// Judul tampil besar di sampul (subjek surel diatur pemanggil, biasanya
	// sama).
	Judul string
	// Preheader = cuplikan di daftar kotak masuk (di samping subjek). Kosong =
	// diturunkan dari paragraf pertama (lalu Sorotan, lalu Status). Dipotong
	// 140 HURUF (rune), bukan byte.
	Preheader string

	// Status tampil sebagai eyebrow huruf kapital di atas judul (mis. "Sedang
	// ditinjau"); Nada memilih warnanya (kosong = NadaInfo).
	Status string
	Nada   Nada

	// Sorotan = fakta utama yang tampil besar di sampul, di bawah judul (mis.
	// "Senin, 7 Desember 2026" atau "Rp450.000"). Teks pendek (≤ 16 huruf:
	// nominal, predikat) tampil 34px; yang lebih panjang (tanggal) 23px.
	// SorotanKet = baris keterangan kecil di bawahnya (mis. "09.48 WIB ·
	// Google Meet"). Keduanya opsional; SorotanKet tanpa Sorotan tetap tampil.
	Sorotan    string
	SorotanKet string

	// Kode tampil sebagai sorotan MONOSPACE di sampul (OTP, voucher, kode
	// unduh); KodeKeterangan = baris kecil di bawahnya (mis. "Berlaku 10
	// menit"). Bila Sorotan juga terisi, Sorotan tampil lebih dulu lalu kode.
	Kode           string
	KodeKeterangan string

	// Sapaan = baris pembuka bernama di badan, mis. SapaanSalam("Ahmad").
	Sapaan string

	// Teks = isi polos; baris kosong memisahkan paragraf.
	Teks string
	// ParagrafHTML dipakai pemanggil yang butuh markup di isi (mis. <strong>).
	// Bila terisi, Teks hanya dipakai untuk versi teks-polos multipart; bila
	// Teks kosong, versi polos diturunkan dari ParagrafHTML dengan tag dilucuti.
	ParagrafHTML []string

	// Rincian = tabel 2 kolom label/nilai (program, tanggal, nominal, ...).
	Rincian []Baris

	// Langkah = daftar bernomor di bawah judul "Yang terjadi selanjutnya".
	Langkah []string

	// CTALabel+CTAURL menjadi tombol di sampul; kosong = tanpa tombol. Tautan
	// mentahnya ikut dicetak di badan — sebagian klien surel menggagalkan
	// tombol bergaya tapi selalu merender tautan teks.
	CTALabel string
	CTAURL   string

	// Bantuan = kotak sekunder di badan (mis. "Terkendala biaya?"), opsional
	// dengan tautan BantuanLabel → BantuanURL.
	Bantuan      string
	BantuanLabel string
	BantuanURL   string

	// Catatan tampil kecil & redup bergaris atas di akhir badan (masa berlaku
	// kode, "abaikan bila bukan kamu", dsb).
	Catatan string

	// Alasan = kalimat kaki "Kamu menerima surel ini karena ..." (kalimat utuh,
	// pemanggil yang merangkai sesuai bahasanya).
	Alasan string
}

// Warna netral struktur (kanvas, kartu, teks) bukan bagian identitas merek —
// konstanta, bukan bidang Merek, supaya dua produk beda warna tetap terasa
// satu keluarga. Semua hex 6 digit (Outlook desktop tak mengenal 8 digit).
// Kontras (WCAG): redup #5f6878 = 5,1:1 di kanvas & 5,6:1 di kartu putih;
// keterangan sampul #d6d3f0 = 6,7:1 di atas #3f3596.
const (
	warnaLatar     = "#f1f3f9"
	warnaKartu     = "#ffffff"
	warnaGaris     = "#e3e7f0"
	warnaLunak     = "#f6f7fb"
	warnaTinta     = "#1f2a37"
	warnaIsi       = "#4a5568"
	warnaRedup     = "#5f6878"
	warnaLembut    = "#ecebfb" // latar angka langkah
	warnaKetSampul = "#d6d3f0" // keterangan sorotan di atas sampul
	warnaTeksCTA   = "#2b2350" // teks tombol di atas aksen emas (10,9:1)
	fontTumpukan   = "-apple-system,'Segoe UI',Roboto,Helvetica,Arial,sans-serif"
	fontKode       = "'SF Mono',Menlo,Consolas,'Courier New',monospace"
	ukuranPola     = "20px 20px" // petak pola tampil; PNG-nya 2x (40x40)
)

// warnaEyebrow: warna teks status di ATAS sampul pekat per nada. NadaInfo
// memakai WarnaAksen merek (lihat warnaStatus). Semuanya ≥ 5:1 di #3f3596.
var warnaEyebrow = map[Nada]string{
	NadaTunggu: "#fcd34d",
	NadaSukses: "#6ee7b7",
	NadaGagal:  "#fca5a5",
}

// warnaEyebrowCerah: padanannya di sampul cerah — semuanya nyaris putih, karena warna
// yang lebih pekat tenggelam. Pembedanya tetap teks status itu sendiri.
var warnaEyebrowCerah = map[Nada]string{
	NadaInfo:   "#fff3a6",
	NadaTunggu: "#fff3a6",
	NadaSukses: "#e3fdec",
	NadaGagal:  "#ffeded",
}

func warnaStatus(n Nada, m Merek) string {
	if m.SampulCerah {
		if w, ok := warnaEyebrowCerah[n]; ok {
			return w
		}
		return "#ffffff"
	}
	if w, ok := warnaEyebrow[n]; ok {
		return w
	}
	return m.WarnaAksen
}

// palet: warna turunan sampul & badan yang bergantung pada SampulCerah.
type palet struct {
	ketSampul, lembut, nomor                             string
	gelapSampul, gelapTautan, gelapNomor, gelapNomorTeks string
}

func (m Merek) palet() palet {
	if m.SampulCerah {
		return palet{"#ffffff", "#e3f1fa", m.WarnaPrimer, "#11425a", "#58bdf1", "#0d2f40", "#b8e2fa"}
	}
	return palet{warnaKetSampul, warnaLembut, m.WarnaPekat, "#2b2568", "#a5a0f5", "#262347", "#c9c5ea"}
}

// gayaKepala: satu-satunya <style>. Klien yang mengabaikannya tetap mendapat
// surel desktop terang inline yang utuh.
func gayaKepala(p palet) string {
	return `<style>` +
		`:root{color-scheme:light dark;supported-color-schemes:light dark;}` +
		`body{margin:0;}` +
		`@media (max-width:480px){` + aturanPonsel + `}` +
		`@media (prefers-color-scheme:dark){` + aturanGelap(p) + `}` +
		`</style>`
}

// aturanPonsel: sisi 22px, judul 24px, tombol penuh selebar kartu.
const aturanPonsel = `.px{padding-left:22px!important;padding-right:22px!important;}` +
	`.h1{font-size:24px!important;}` +
	`.cta{width:100%!important;}` +
	`.cta a{display:block!important;text-align:center!important;}` +
	`.sb-kode{letter-spacing:.14em!important;}`

// aturanGelap: palet gelap. Sampul tetap warna pekat, hanya lebih dalam —
// sengaja background-COLOR (bukan shorthand background) supaya gambar pola
// tidak ikut terhapus.
func aturanGelap(p palet) string {
	return `.sb-latar{background:#0f1420!important;}` +
		`.sb-sampul{background-color:` + p.gelapSampul + `!important;}` +
		`.sb-kartu{background:#171d2b!important;border-color:#2a3447!important;}` +
		`.sb-lunak{background:#1c2333!important;}` +
		`.sb-garis{border-color:#2a3447!important;}` +
		`.sb-tinta{color:#e6ebf2!important;}` +
		`.sb-isi{color:#c3cad6!important;}` +
		`.sb-redup{color:#97a1b0!important;}` +
		`.sb-tautan{color:` + p.gelapTautan + `!important;}` +
		`.sb-nomor{background:` + p.gelapNomor + `!important;color:` + p.gelapNomorTeks + `!important;}`
}

// kamus: string kerangka per bahasa.
type kamus struct {
	tombolGagal string // "Tombol tidak berfungsi? Buka"
	otomatisA   string // "Email otomatis dari "
	otomatisB   string // ", mohon tidak dibalas."
	bantuanA    string // " Butuh bantuan? "
	tanyaJawab  string
	langkah     string
	kode        string
	aturNotif   string
}

var kamusBahasa = map[string]kamus{
	ID: {
		tombolGagal: "Tombol tidak berfungsi? Buka",
		otomatisA:   "Email otomatis dari ",
		otomatisB:   ", mohon tidak dibalas.",
		bantuanA:    " Butuh bantuan? ",
		tanyaJawab:  "Tanya jawab",
		langkah:     "Yang terjadi selanjutnya",
		kode:        "Kode",
		aturNotif:   "Atur notifikasi",
	},
	EN: {
		tombolGagal: "Button not working? Open",
		otomatisA:   "Automated email from ",
		otomatisB:   ", please do not reply.",
		bantuanA:    " Need help? Visit our ",
		tanyaJawab:  "FAQ",
		langkah:     "What happens next",
		kode:        "Code",
		aturNotif:   "Manage notifications",
	},
}

func (s Surat) bahasa() string { return NormalisasiBahasa(s.Bahasa) }
func (s Surat) kamus() kamus   { return kamusBahasa[s.bahasa()] }

// tautanBantuan memilih tautan Tanya Jawab sesuai bahasa surel.
func (m Merek) tautanBantuan(bahasa string) string {
	if bahasa == EN && m.TautanBantuanEN != "" {
		return m.TautanBantuanEN
	}
	return m.TautanBantuan
}

// polaAman: PolaURL yang boleh masuk ke url() CSS inline tanpa kutip. Karakter
// yang bisa menutup url()/atribut atau memecah deklarasi ditolak.
func (m Merek) polaAman() string {
	u := strings.TrimSpace(m.PolaURL)
	if u == "" || strings.ContainsAny(u, " \t\r\n'\"()\\;<>") {
		return ""
	}
	return u
}

// batasPreheader dalam HURUF. Dulu dipotong per byte (pre[:140]) sehingga
// huruf multibyte (’ — é) bisa terbelah jadi karakter rusak.
const batasPreheader = 140

// potongRune memotong s menjadi paling banyak n rune (bukan byte).
func potongRune(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n-1])) + "…"
}

// preheader: Preheader eksplisit, atau paragraf pertama isi, lalu Sorotan,
// lalu Status — spasi dirapikan, dipotong per rune. Kode TIDAK pernah dipakai
// (cuplikan kotak masuk terbaca siapa pun di dekat ponsel).
func (s Surat) preheader() string {
	pre := s.Preheader
	if pre == "" {
		pre = s.Teks
		if len(s.ParagrafHTML) > 0 {
			pre = lucutiTag(s.ParagrafHTML[0])
		}
		if strings.TrimSpace(pre) == "" {
			pre = strings.TrimSpace(s.Sorotan + " " + s.SorotanKet)
		}
		if pre == "" {
			pre = s.Status
		}
	}
	return potongRune(strings.Join(strings.Fields(pre), " "), batasPreheader)
}

// sorotanPendek: batas huruf sorotan yang tampil 34px (nominal, predikat);
// selebihnya (tanggal, nama) 23px supaya tetap muat satu-dua baris di ponsel.
const sorotanPendek = 16

// tanpaSkema: "https://x.id/a" → "x.id/a" untuk teks tautan cadangan (href
// tetap utuh).
func tanpaSkema(u string) string {
	for _, p := range []string{"https://", "http://"} {
		if strings.HasPrefix(strings.ToLower(u), p) {
			return u[len(p):]
		}
	}
	return u
}

// adaBadan: apakah ada isi untuk badan putih. Tanpa badan, sampul menjadi
// kartu utuh (radius di keempat sudut).
func (s Surat) adaBadan() bool {
	return s.Sapaan != "" || len(s.paragrafSemua()) > 0 || len(s.rincianTerisi()) > 0 ||
		len(s.langkahTerisi()) > 0 || s.adaCTA() || s.Bantuan != "" || s.Catatan != ""
}

func (s Surat) adaCTA() bool { return s.CTALabel != "" && s.CTAURL != "" }

// gayaOutlook: huruf untuk Outlook desktop saja. Kode tetap berhuruf lebar tetap.
func (s Surat) gayaOutlook() string {
	kode := ""
	if s.Kode != "" {
		kode = `.sb-kode{font-family:Consolas,'Courier New',monospace!important;}`
	}
	return `<!--[if mso]><style>*{font-family:Arial,sans-serif!important;}` + kode + `</style><![endif]-->`
}

// HTML merender surat menjadi dokumen surel utuh dengan identitas m.
func (s Surat) HTML(m Merek) string {
	k := s.kamus()
	bhs := s.bahasa()
	var b strings.Builder
	b.Grow(10240)

	tulis := func(xs ...string) {
		for _, x := range xs {
			b.WriteString(x)
		}
	}
	esc := html.EscapeString
	font := func(berat, ukuran string) string { return `font:` + berat + ` ` + ukuran + ` ` + fontTumpukan + `;` }

	tulis(`<!doctype html><html lang="`, bhs, `" dir="ltr"><head><meta charset="utf-8">`,
		`<meta name="viewport" content="width=device-width,initial-scale=1">`,
		`<meta http-equiv="x-ua-compatible" content="ie=edge">`,
		`<meta name="color-scheme" content="light dark"><meta name="supported-color-schemes" content="light dark">`,
		`<title>`, esc(s.Judul), `</title>`, gayaKepala(m.palet()), s.gayaOutlook(), `</head>`,
		`<body class="sb-latar" style="margin:0;padding:0;background:`, warnaLatar, `;-webkit-text-size-adjust:100%;">`)

	// Preheader: cuplikan di daftar masuk, di samping subjek. Tanpa ini yang
	// tampil adalah teks pertama dokumen — nama merek di sampul. Pengisi
	// &zwnj;&nbsp; mencegah klien menyambung cuplikan dengan teks isi.
	tulis(`<div style="display:none;max-height:0;overflow:hidden;mso-hide:all;font-size:1px;line-height:1px;color:`, warnaLatar, `;">`,
		esc(s.preheader()), strings.Repeat("&#847;&zwnj;&nbsp;", 24), `</div>`)

	tulis(`<table role="presentation" class="sb-latar" width="100%" cellpadding="0" cellspacing="0" border="0" style="background:`, warnaLatar, `;">`,
		`<tr><td align="center" style="padding:28px 12px;">`,
		// Tabel hantu: Outlook desktop mengabaikan max-width dan melebarkan surel selebar jendela.
		`<!--[if mso]><table role="presentation" width="600" align="center" cellpadding="0" cellspacing="0" border="0"><tr><td><![endif]-->`,
		`<table role="presentation" width="600" cellpadding="0" cellspacing="0" border="0" style="width:100%;max-width:600px;">`)

	// ── SAMPUL ───────────────────────────────────────────────────────────────
	badan := s.adaBadan()
	radius := `20px 20px 0 0`
	if !badan {
		radius = `20px`
	}
	pola := m.polaAman()
	tulis(`<tr><td class="px sb-sampul" bgcolor="`, esc(m.WarnaPekat), `"`)
	if pola != "" {
		tulis(` background="`, esc(pola), `"`)
	}
	tulis(` style="background-color:`, m.WarnaPekat, `;`)
	if pola != "" {
		tulis(`background-image:url(`, esc(pola), `);background-repeat:repeat;background-size:`, ukuranPola, `;`)
	}
	tulis(`border-radius:`, radius, `;padding:26px 36px 34px;">`)

	// Logo + wordmark.
	tulis(`<table role="presentation" cellpadding="0" cellspacing="0" border="0"><tr>`)
	if m.LogoURL != "" {
		tulis(`<td style="padding-right:10px;vertical-align:middle;">`,
			// alt kosong: namanya tertulis tepat di sebelahnya — pembaca layar tak menyebutnya dua kali.
			`<img src="`, esc(m.LogoURL), `" width="26" height="26" alt="" `,
			`style="display:block;width:26px;height:26px;border:0;outline:none;text-decoration:none;"></td>`)
	}
	tulis(`<td style="vertical-align:middle;`, font("800", "16px/1.2"), `color:#ffffff;">`, esc(m.Nama), `</td></tr></table>`)

	// Eyebrow status → judul → garis aksen.
	jarakJudul := `30px`
	if s.Status != "" {
		tulis(`<div style="margin:30px 0 10px;`, font("800", "12px/1.4"), `letter-spacing:.16em;text-transform:uppercase;color:`,
			warnaStatus(s.Nada, m), `;">`, esc(s.Status), `</div>`)
		jarakJudul = `0`
	}
	tulis(`<h1 class="h1" style="margin:`, jarakJudul, ` 0 16px;`, font("800", "28px/1.25"), `color:#ffffff;">`, esc(s.Judul), `</h1>`)

	adaSorot := s.Sorotan != "" || s.SorotanKet != "" || s.Kode != ""
	jarakGaris := `0`
	if adaSorot || s.adaCTA() {
		jarakGaris = `16px`
	}
	tulis(`<div style="height:2px;width:48px;background:`, m.WarnaAksen, `;margin:0 0 `, jarakGaris, `;font-size:0;line-height:0;">&nbsp;</div>`)

	// Sorotan: fakta utama besar + keterangan.
	if s.Sorotan != "" {
		ukuran := `23px/1.3`
		if utf8.RuneCountInString(s.Sorotan) <= sorotanPendek {
			ukuran = `34px/1.2`
		}
		tulis(`<div style="`, font("800", ukuran), `color:#ffffff;">`, esc(s.Sorotan), `</div>`)
	}
	if s.SorotanKet != "" {
		tulis(`<div style="margin:4px 0 0;`, font("600", "15px/1.5"), `color:`, m.palet().ketSampul, `;">`, esc(s.SorotanKet), `</div>`)
	}
	if s.Kode != "" {
		atas := `0`
		if s.Sorotan != "" || s.SorotanKet != "" {
			atas = `16px`
		}
		ukuran := `38px`
		if utf8.RuneCountInString(s.Kode) > 8 {
			ukuran = `26px`
		}
		tulis(`<div class="sb-kode" style="margin:`, atas, ` 0 0;font:700 `, ukuran, `/1.2 `, fontKode, `;letter-spacing:.24em;color:#ffffff;word-break:break-all;">`,
			esc(s.Kode), `</div>`)
		if s.KodeKeterangan != "" {
			tulis(`<div style="margin:4px 0 0;`, font("600", "15px/1.5"), `color:`, m.palet().ketSampul, `;">`, esc(s.KodeKeterangan), `</div>`)
		}
	}

	// Tombol CTA beraksen di dalam sampul (antipeluru: <td> berwarna + <a>).
	if s.adaCTA() {
		atas := `0`
		if adaSorot {
			atas = `22px`
		}
		tulis(`<table role="presentation" class="cta" cellpadding="0" cellspacing="0" border="0" style="margin:`, atas, ` 0 0;"><tr>`,
			`<td align="center" bgcolor="`, esc(m.WarnaAksen), `" style="background:`, m.WarnaAksen, `;border-radius:999px;">`,
			`<a href="`, esc(s.CTAURL), `" target="_blank" style="display:inline-block;padding:14px 28px;`, font("700", "15px/1.2"),
			`color:`, warnaTeksCTA, `;text-decoration:none;border-radius:999px;">`, esc(s.CTALabel), `</a></td></tr></table>`)
	}
	tulis(`</td></tr>`)

	// ── BADAN ────────────────────────────────────────────────────────────────
	if badan {
		tulis(`<tr><td class="px sb-kartu" style="background:`, warnaKartu, `;border:1px solid `, warnaGaris,
			`;border-top:0;border-radius:0 0 20px 20px;padding:26px 36px 30px;">`)
		// pertama: blok pertama badan tak diberi jarak atas (padding sudah cukup).
		pertama := true
		jarak := func(px string) string {
			if pertama {
				pertama = false
				return `0`
			}
			return px
		}
		paragraf := func(isiHTML, atas string) {
			tulis(`<p class="sb-isi" style="margin:`, jarak(atas), ` 0 0;`, font("400", "15px/1.65"), `color:`, warnaIsi, `;">`, isiHTML, `</p>`)
		}
		if s.Sapaan != "" {
			paragraf(esc(s.Sapaan), `0`)
		}
		for i, p := range s.paragrafSemua() {
			atas := `12px`
			if i == 0 && s.Sapaan != "" {
				atas = `10px`
			}
			paragraf(p, atas)
		}

		// Nilai boleh patah di mana saja: alamat email atau tautan panjang tanpa itu melebarkan
		// surel melewati layar ponsel. Labelnya tidak, supaya katanya tetap utuh.
		if baris := s.rincianTerisi(); len(baris) > 0 {
			tulis(`<table role="presentation" class="sb-lunak" width="100%" cellpadding="0" cellspacing="0" border="0" style="margin:`, jarak(`18px`),
				` 0 0;background:`, warnaLunak, `;border-radius:12px;border-collapse:separate;">`)
			for i, r := range baris {
				garis := `border-bottom:1px solid ` + warnaGaris + `;`
				if i == len(baris)-1 {
					garis = ""
				}
				tulis(`<tr>`,
					`<td class="sb-redup sb-garis" width="34%" style="padding:11px 12px 11px 16px;vertical-align:top;`, garis, font("400", "14px/1.5"), `color:`, warnaRedup, `;">`, esc(r.Label), `</td>`,
					`<td class="sb-tinta sb-garis" style="padding:11px 16px 11px 0;vertical-align:top;word-break:break-word;overflow-wrap:anywhere;`, garis, font("600", "14px/1.5"), `color:`, warnaTinta, `;">`, esc(r.Nilai), `</td>`,
					`</tr>`)
			}
			tulis(`</table>`)
		}

		if langkah := s.langkahTerisi(); len(langkah) > 0 {
			tulis(`<p class="sb-tinta" style="margin:`, jarak(`22px`), ` 0 8px;`, font("700", "14px/1.5"), `color:`, warnaTinta, `;">`, esc(k.langkah), `</p>`,
				`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0">`)
			for i, l := range langkah {
				tulis(`<tr><td width="32" style="padding:4px 10px 4px 0;vertical-align:top;">`,
					`<div class="sb-nomor" style="width:22px;height:22px;border-radius:11px;background:`, m.palet().lembut, `;color:`, m.palet().nomor, `;text-align:center;`, font("700", "12px/22px"), `">`,
					strconv.Itoa(i+1), `</div></td>`,
					`<td class="sb-isi" style="padding:4px 0;vertical-align:top;`, font("400", "14px/1.55"), `color:`, warnaIsi, `;">`, esc(l), `</td></tr>`)
			}
			tulis(`</table>`)
		}

		// Tautan mentah cadangan untuk klien yang menggagalkan tombol bergaya.
		if s.adaCTA() {
			u := esc(s.CTAURL)
			tulis(`<p class="sb-redup" style="margin:`, jarak(`18px`), ` 0 0;`, font("400", "12px/1.6"), `color:`, warnaRedup, `;word-break:break-all;">`,
				esc(k.tombolGagal), ` <a class="sb-tautan" href="`, u, `" target="_blank" style="color:`, m.WarnaPrimer, `;">`, esc(tanpaSkema(s.CTAURL)), `</a></p>`)
		}

		if s.Bantuan != "" {
			tulis(`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="margin:`, jarak(`16px`), ` 0 0;"><tr>`,
				`<td class="sb-lunak sb-isi" style="background:`, warnaLunak, `;border-radius:12px;padding:12px 16px;`, font("400", "13px/1.6"), `color:`, warnaIsi, `;">`,
				esc(s.Bantuan))
			if s.BantuanLabel != "" && s.BantuanURL != "" {
				tulis(` <a class="sb-tautan" href="`, esc(s.BantuanURL), `" target="_blank" style="color:`, m.WarnaPrimer, `;font-weight:600;">`, esc(s.BantuanLabel), `</a>`)
			}
			tulis(`</td></tr></table>`)
		}

		if s.Catatan != "" {
			tulis(`<p class="sb-redup sb-garis" style="margin:`, jarak(`18px`), ` 0 0;padding-top:14px;border-top:1px solid `, warnaGaris, `;`, font("400", "13px/1.6"), `color:`, warnaRedup, `;">`,
				esc(s.Catatan), `</p>`)
		}
		tulis(`</td></tr>`)
	}

	// ── KAKI ─────────────────────────────────────────────────────────────────
	tautan := func(href, label string) string {
		return `<a class="sb-tautan" href="` + esc(href) + `" target="_blank" style="color:` + m.WarnaPrimer + `;text-decoration:none;font-weight:600;">` + esc(label) + `</a>`
	}
	tulis(`<tr><td align="center" class="px sb-redup" style="padding:20px 12px 0;`, font("400", "12px/1.7"), `color:`, warnaRedup, `;">`)
	if s.Alasan != "" || m.TautanPengaturan != "" {
		if s.Alasan != "" {
			tulis(esc(s.Alasan))
		}
		if m.TautanPengaturan != "" {
			if s.Alasan != "" {
				tulis(` `)
			}
			tulis(tautan(m.TautanPengaturan, k.aturNotif))
		}
		tulis(`<br>`)
	}
	tulis(esc(k.otomatisA))
	if m.BasisURL != "" {
		tulis(`<a class="sb-tinta" href="`, esc(m.BasisURL), `" target="_blank" style="color:`, warnaTinta, `;text-decoration:none;font-weight:700;">`, esc(m.Nama), `</a>`)
	} else {
		tulis(`<b class="sb-tinta" style="color:`, warnaTinta, `;">`, esc(m.Nama), `</b>`)
	}
	tulis(esc(k.otomatisB))
	if tb := m.tautanBantuan(bhs); tb != "" {
		tulis(esc(k.bantuanA), tautan(tb, k.tanyaJawab))
	}
	tulis(`<br>© `, strconv.Itoa(time.Now().Year()), ` `, esc(m.Nama), `</td></tr>`)

	tulis(`</table><!--[if mso]></td></tr></table><![endif]--></td></tr></table></body></html>`)
	return b.String()
}

// TeksPolos sama dengan TeksPolosUntuk tanpa merek: kakinya hanya kalimat alasan.
// Pakai TeksPolosUntuk supaya penerima teks polos juga tahu pengirimnya dan punya
// jalan mengatur notifikasi.
func (s Surat) TeksPolos() string { return s.TeksPolosUntuk(Merek{}) }

// TeksPolosUntuk merender versi text/plain untuk bagian multipart — klien tanpa HTML
// dan penyaring spam sama-sama menghargainya. Urutannya mengikuti versi HTML:
// isi sampul (status, judul, sorotan, kode, tombol), badan, lalu kaki m (alasan,
// "Atur notifikasi", pengirim, "Tanya jawab").
func (s Surat) TeksPolosUntuk(m Merek) string {
	k := s.kamus()
	var bagian []string
	tambah := func(x string) {
		if x = strings.TrimSpace(x); x != "" {
			bagian = append(bagian, x)
		}
	}
	if s.Status != "" {
		tambah("[" + s.Status + "]")
	}
	tambah(s.Judul)
	tambah(strings.TrimSpace(s.Sorotan + "\n" + s.SorotanKet))
	if s.Kode != "" {
		kode := k.kode + ": " + s.Kode
		if s.KodeKeterangan != "" {
			kode += " (" + s.KodeKeterangan + ")"
		}
		tambah(kode)
	}
	if s.adaCTA() {
		tambah(s.CTALabel + ": " + s.CTAURL)
	}
	tambah(s.Sapaan)
	if s.Teks != "" {
		tambah(s.Teks)
	} else {
		for _, p := range s.ParagrafHTML {
			tambah(lucutiTag(p))
		}
	}
	if baris := s.rincianTerisi(); len(baris) > 0 {
		var r strings.Builder
		for i, x := range baris {
			if i > 0 {
				r.WriteString("\n")
			}
			r.WriteString(x.Label + ": " + x.Nilai)
		}
		tambah(r.String())
	}
	if langkah := s.langkahTerisi(); len(langkah) > 0 {
		var r strings.Builder
		r.WriteString(k.langkah + ":")
		for i, l := range langkah {
			r.WriteString("\n" + strconv.Itoa(i+1) + ". " + l)
		}
		tambah(r.String())
	}
	if s.Bantuan != "" {
		x := s.Bantuan
		if s.BantuanLabel != "" && s.BantuanURL != "" {
			x += " " + s.BantuanLabel + ": " + s.BantuanURL
		}
		tambah(x)
	}
	tambah(s.Catatan)
	kaki := []string{strings.TrimSpace(s.Alasan)}
	if m.TautanPengaturan != "" {
		kaki = append(kaki, k.aturNotif+": "+m.TautanPengaturan)
	}
	if m.Nama != "" {
		kaki = append(kaki, k.otomatisA+m.Nama+k.otomatisB)
	}
	if tb := m.tautanBantuan(s.bahasa()); tb != "" {
		kaki = append(kaki, strings.TrimSpace(k.bantuanA)+" "+k.tanyaJawab+": "+tb)
	}
	tambah(strings.Join(kaki, "\n"))
	return strings.Join(bagian, "\n\n")
}

// rincianTerisi: baris rincian tanpa label/nilai kosong.
func (s Surat) rincianTerisi() []Baris {
	out := make([]Baris, 0, len(s.Rincian))
	for _, r := range s.Rincian {
		if strings.TrimSpace(r.Label) != "" && strings.TrimSpace(r.Nilai) != "" {
			out = append(out, r)
		}
	}
	return out
}

// langkahTerisi: langkah tanpa entri kosong.
func (s Surat) langkahTerisi() []string {
	out := make([]string, 0, len(s.Langkah))
	for _, l := range s.Langkah {
		if strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	return out
}

// paragrafSemua: isi kartu sebagai potongan HTML per paragraf, apa pun bentuk
// masukannya (Teks polos di-escape + dipecah di baris kosong; ParagrafHTML
// dipakai apa adanya).
func (s Surat) paragrafSemua() []string {
	if len(s.ParagrafHTML) > 0 {
		return s.ParagrafHTML
	}
	potongan := strings.Split(strings.ReplaceAll(s.Teks, "\r\n", "\n"), "\n\n")
	out := make([]string, 0, len(potongan))
	for _, p := range potongan {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		out = append(out, strings.ReplaceAll(html.EscapeString(p), "\n", "<br>"))
	}
	return out
}

// lucutiTag membuang tag HTML sederhana untuk versi teks-polos/preheader.
// Bukan sanitiser umum — masukannya markup milik service sendiri.
func lucutiTag(s string) string {
	var b strings.Builder
	dalam := false
	for _, r := range s {
		switch {
		case r == '<':
			dalam = true
		case r == '>':
			dalam = false
		case !dalam:
			b.WriteRune(r)
		}
	}
	return html.UnescapeString(strings.TrimSpace(b.String()))
}

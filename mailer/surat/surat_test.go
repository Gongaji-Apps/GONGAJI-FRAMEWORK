package surat

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func merekUji() Merek { return GoNgaji("https://learning.gongaji.id/") }

// Isi surel datang dari data (nama pengguna, judul pengumuman admin) — cetakan
// harus meng-escape-nya, bukan mempercayainya.
func TestHTMLMengEscapeIsi(t *testing.T) {
	s := Surat{Judul: `Halo <b>&`, Teks: "baris <script>satu</script>\n\nparagraf & dua"}
	h := s.HTML(merekUji())
	if strings.Contains(h, "<script>") {
		t.Fatalf("isi tidak di-escape: %q", h)
	}
	for _, mau := range []string{"Halo &lt;b&gt;&amp;", "baris &lt;script&gt;", "paragraf &amp; dua"} {
		if !strings.Contains(h, mau) {
			t.Fatalf("escape hilang, mencari %q", mau)
		}
	}
}

func TestHTMLTombolDanKode(t *testing.T) {
	s := Surat{Judul: "J", Teks: "isi", Kode: "AB12CD", CTALabel: "Buka", CTAURL: "https://x/y?a=1&b=2"}
	h := s.HTML(merekUji())
	if !strings.Contains(h, "AB12CD") {
		t.Fatal("kode tidak dirender")
	}
	// URL di atribut href harus ter-escape (& -> &amp;) dan tautan mentahnya ikut dicetak.
	if !strings.Contains(h, `href="https://x/y?a=1&amp;b=2"`) {
		t.Fatal("href CTA tidak ter-escape / hilang")
	}
	if strings.Count(h, `href="https://x/y?a=1&amp;b=2"`) < 2 {
		t.Fatal("tautan mentah cadangan tidak dicetak di badan")
	}
	// Teks tautan cadangan tanpa skema (href tetap utuh).
	if !strings.Contains(h, `>x/y?a=1&amp;b=2</a>`) {
		t.Fatal("teks tautan cadangan tidak dipendekkan")
	}
}

// Tanpa CTA dan kode: tak boleh ada sisa markup tombol/kotak kosong.
func TestHTMLTanpaCTA(t *testing.T) {
	h := Surat{Judul: "J", Teks: "isi"}.HTML(merekUji())
	if strings.Contains(h, "Tombol tidak berfungsi") || strings.Contains(h, "Courier") {
		t.Fatal("markup tombol/kode muncul padahal tidak diminta")
	}
}

func TestTeksPolosMenurunkanParagrafHTML(t *testing.T) {
	s := Surat{Judul: "J", ParagrafHTML: []string{"<p>halo <strong>dunia</strong></p>", "baris &amp; dua"},
		CTALabel: "Buka", CTAURL: "https://x"}
	teks := s.TeksPolos()
	if strings.Contains(teks, "<") || !strings.Contains(teks, "halo dunia") || !strings.Contains(teks, "baris & dua") {
		t.Fatalf("teks polos salah: %q", teks)
	}
	if !strings.Contains(teks, "Buka: https://x") {
		t.Fatalf("CTA tak tercantum di teks polos: %q", teks)
	}
}

// Merek adalah parameter: warna & nama datang dari m, dan garis miring buntut
// basis URL dirapikan supaya tautan kaki tidak berujung "//faq".
func TestMerekDiterapkan(t *testing.T) {
	m := GoNgaji("https://contoh.id/")
	if m.BasisURL != "https://contoh.id" || m.TautanBantuan != "https://contoh.id/faq" {
		t.Fatalf("normalisasi basis URL salah: %+v", m)
	}
	m2 := Merek{Nama: "Toko <X>", WarnaPrimer: "#111111", WarnaPekat: "#222222", WarnaAksen: "#333333", BasisURL: "https://toko.id"}
	h := Surat{Judul: "J", Teks: "isi", CTALabel: "B", CTAURL: "https://x"}.HTML(m2)
	for _, mau := range []string{"#111111", "#222222", "#333333", "Toko &lt;X&gt;"} {
		if !strings.Contains(h, mau) {
			t.Fatalf("identitas merek tak diterapkan, mencari %q", mau)
		}
	}
	if strings.Contains(h, "Tanya jawab") {
		t.Fatal("baris bantuan muncul padahal TautanBantuan kosong")
	}
}

// Preheader dipotong per HURUF: huruf multibyte (’ —) tak boleh terbelah jadi
// byte UTF-8 rusak seperti saat dipotong pre[:140].
func TestPreheaderDipotongPerRune(t *testing.T) {
	panjang := strings.Repeat("—’", 100) // 200 rune, 600 byte
	s := Surat{Judul: "J", Teks: panjang}
	pre := s.preheader()
	if !utf8Sah(pre) {
		t.Fatalf("preheader memuat UTF-8 rusak: %q", pre)
	}
	if n := len([]rune(pre)); n != batasPreheader {
		t.Fatalf("panjang preheader %d rune, mau %d", n, batasPreheader)
	}
	if (Surat{Judul: "J", Preheader: "eksplisit", Teks: "isi"}).preheader() != "eksplisit" {
		t.Fatal("Preheader eksplisit tidak dipakai")
	}
}

func utf8Sah(s string) bool { return utf8.ValidString(s) }

// Mode gelap: meta color-scheme light dark + lapisan <style>; palet inline
// tetap terang lengkap. Tak boleh ada hex 8 digit (Outlook desktop) dan warna
// redup lama yang gagal kontras.
func TestModeGelapDanPalet(t *testing.T) {
	h := Surat{Judul: "J", Teks: "isi", Status: "S", CTALabel: "B", CTAURL: "https://x"}.HTML(merekUji())
	for _, mau := range []string{`content="light dark"`, `prefers-color-scheme:dark`, `class="px sb-kartu"`} {
		if !strings.Contains(h, mau) {
			t.Fatalf("lapisan mode gelap hilang, mencari %q", mau)
		}
	}
	if strings.Contains(h, "#8792a4") || strings.Contains(h, "#ffffffb3") {
		t.Fatal("warna lama (kontras rendah / hex 8 digit) masih dipakai")
	}
	for i := 0; i+9 < len(h); i++ {
		if h[i] == '#' && heksa(h[i+1:i+9]) && !heksa(h[i+9:i+10]) {
			t.Fatalf("hex 8 digit ditemukan: %q", h[i:i+9])
		}
	}
}

func heksa(s string) bool {
	for _, r := range s {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return false
		}
	}
	return s != ""
}

// Kerangka E4: chip status, sapaan, kotak kode + keterangan, tabel rincian,
// langkah bernomor, kotak bantuan, alasan — semuanya di-escape.
func TestKerangkaKartuRincian(t *testing.T) {
	s := Surat{
		Judul: "Beasiswamu diterima", Status: "Terpilih <x>", Nada: NadaSukses,
		Sapaan: SapaanSalam("  Ahmad   <b> "), Teks: "isi",
		Kode: "BSW-1", KodeKeterangan: "Bebas biaya penuh",
		Rincian: []Baris{{"Program", "Beasiswa & Batch 1"}, {"Kosong", ""}},
		Langkah: []string{"Satu", "", "Dua"},
		Bantuan: "Terkendala biaya?", BantuanLabel: "Lihat cicilan", BantuanURL: "https://x/biaya",
		Alasan: "Kamu menerima surel ini karena mengajukan beasiswa.",
	}
	h := s.HTML(merekUji())
	for _, mau := range []string{
		"Terpilih &lt;x&gt;", "#6ee7b7", "Assalamu’alaikum Ahmad &lt;b&gt;,", "BSW-1", "Bebas biaya penuh",
		"Beasiswa &amp; Batch 1", "Yang terjadi selanjutnya", ">2</div>", "Lihat cicilan", "mengajukan beasiswa",
		`logogram-gongaji-white.png" width="26" height="26" alt=""`,
	} {
		if !strings.Contains(h, mau) {
			t.Fatalf("bagian kerangka hilang, mencari %q", mau)
		}
	}
	if strings.Contains(h, ">Kosong<") || strings.Contains(h, ">3</div>") {
		t.Fatal("baris rincian/langkah kosong ikut dirender")
	}
	teks := s.TeksPolos()
	for _, mau := range []string{"[Terpilih <x>]", "Program: Beasiswa & Batch 1", "1. Satu\n2. Dua", "Kode: BSW-1 (Bebas biaya penuh)", "Lihat cicilan: https://x/biaya"} {
		if !strings.Contains(teks, mau) {
			t.Fatalf("teks polos kurang %q:\n%s", mau, teks)
		}
	}
}

// Satu surel = satu bahasa: kerangka Inggris + tautan FAQ /en/faq; nilai
// bahasa tak dikenal jatuh ke ID.
func TestBahasaKerangka(t *testing.T) {
	en := Surat{Bahasa: "EN-us", Judul: "J", Teks: "isi", Langkah: []string{"a"}, CTALabel: "Go", CTAURL: "https://x"}.HTML(merekUji())
	for _, mau := range []string{`<html lang="en"`, "Button not working?", "What happens next", "please do not reply", "https://learning.gongaji.id/en/faq"} {
		if !strings.Contains(en, mau) {
			t.Fatalf("kerangka Inggris kurang %q", mau)
		}
	}
	if strings.Contains(en, "Tombol tidak berfungsi") {
		t.Fatal("string Indonesia bocor ke surel Inggris")
	}
	id := Surat{Bahasa: "fr", Judul: "J", Teks: "isi"}.HTML(merekUji())
	if !strings.Contains(id, `<html lang="id"`) || !strings.Contains(id, "mohon tidak dibalas") {
		t.Fatal("bahasa tak dikenal tidak jatuh ke ID")
	}
	if SapaanSalam("") != "Assalamu’alaikum," {
		t.Fatal("sapaan tanpa nama salah")
	}
}

// Nilai rincian yang panjang tanpa spasi (alamat email, tautan) boleh patah di tengah;
// tanpa itu surelnya melebar melewati layar ponsel 320–360 px.
func TestRincianPanjangBolehPatah(t *testing.T) {
	h := Surat{Judul: "J", Rincian: []Baris{{"Akun", "muhammadfauzan.rahman.alhafizh@contoh.id"}}}.HTML(merekUji())
	sel := bagian(h[strings.Index(h, ">Akun</td>"):], `<td class="sb-tinta`, ">muhammadfauzan")
	if !strings.Contains(sel, "word-break:break-word;") || !strings.Contains(sel, "overflow-wrap:anywhere;") {
		t.Fatalf("sel nilai rincian tak boleh patah: %q", sel)
	}
}

// Outlook desktop: tabel hantu 600px yang berpasangan, dan huruf cadangan yang tak
// mengubah huruf kode. Klien lain membacanya sebagai komentar.
func TestOutlookDesktop(t *testing.T) {
	h := Surat{Judul: "J", Teks: "isi", Kode: "482107"}.HTML(merekUji())
	if strings.Count(h, "<!--[if mso]>") != 3 || strings.Count(h, "<![endif]-->") != 3 {
		t.Fatal("komentar bersyarat Outlook tak lengkap")
	}
	for _, mau := range []string{`<!--[if mso]><table role="presentation" width="600"`, `<!--[if mso]></td></tr></table><![endif]-->`, "*{font-family:Arial,sans-serif!important;}.sb-kode{font-family:Consolas"} {
		if !strings.Contains(h, mau) {
			t.Fatalf("penanganan Outlook kurang %q", mau)
		}
	}
}

// Teks polos bermerek menutup dengan kaki yang sama dengan HTML; tanpa merek
// keluarannya persis seperti sebelumnya.
func TestTeksPolosKaki(t *testing.T) {
	m := merekUji()
	m.TautanPengaturan = "https://learning.gongaji.id/profil/notifikasi"
	s := Surat{Judul: "J", Teks: "isi", Alasan: "Kamu menerima email ini karena X."}
	mau := "J\n\nisi\n\nKamu menerima email ini karena X.\nAtur notifikasi: https://learning.gongaji.id/profil/notifikasi\n" +
		"Email otomatis dari Go Ngaji, mohon tidak dibalas.\nButuh bantuan? Tanya jawab: https://learning.gongaji.id/faq"
	if got := s.TeksPolosUntuk(m); got != mau {
		t.Fatalf("kaki teks polos:\n%s\nmau:\n%s", got, mau)
	}
	if got := s.TeksPolos(); got != "J\n\nisi\n\nKamu menerima email ini karena X." {
		t.Fatalf("teks polos tanpa merek berubah:\n%s", got)
	}
	s.Bahasa = EN
	if got := s.TeksPolosUntuk(m); !strings.Contains(got, "please do not reply.\nNeed help? Visit our FAQ: https://learning.gongaji.id/en/faq") {
		t.Fatalf("kaki teks polos Inggris:\n%s", got)
	}
}

// Merek tanpa logo → tanpa <img>; basis kosong → tanpa tautan logo/bantuan.
func TestTanpaLogo(t *testing.T) {
	m := GoNgaji("")
	if m.LogoURL != "" || m.TautanBantuan != "" {
		t.Fatalf("basis kosong tak boleh menghasilkan URL relatif: %+v", m)
	}
	if strings.Contains(Surat{Judul: "J"}.HTML(m), "<img") {
		t.Fatal("<img> muncul padahal LogoURL kosong")
	}
}

// bagian: potongan HTML di antara dua penanda (untuk memeriksa letak).
func bagian(h, dari, sampai string) string {
	i := strings.Index(h, dari)
	if i < 0 {
		return ""
	}
	h = h[i:]
	if j := strings.Index(h, sampai); j >= 0 {
		return h[:j]
	}
	return h
}

// Kerangka Sampul: eyebrow status, judul, sorotan + keterangan, dan tombol
// berada DI SAMPUL; sapaan, rincian, tautan cadangan di BADAN.
func TestSampulSorotanDanTombol(t *testing.T) {
	s := Surat{
		Judul: "Jadwal kelas demo dibuka", Status: "Kelas demo", Sapaan: SapaanSalam("Budi"),
		Sorotan: "Senin, 7 Desember 2026", SorotanKet: "09.48 WIB · <Meet>",
		Teks: "isi", Rincian: []Baris{{"Kelas", "Ikhwan"}},
		CTALabel: "Ajukan kelas demo", CTAURL: "https://learning.gongaji.id/kelas-demo",
	}
	h := s.HTML(merekUji())
	sampul := bagian(h, `class="px sb-sampul"`, `class="px sb-kartu"`)
	badan := bagian(h, `class="px sb-kartu"`, `class="px sb-redup"`)
	for _, mau := range []string{"Kelas demo", "Jadwal kelas demo dibuka", "Senin, 7 Desember 2026", "09.48 WIB · &lt;Meet&gt;",
		`class="cta"`, ">Ajukan kelas demo</a>", "#2b2350", "#ffc748", "font:800 23px/1.3"} {
		if !strings.Contains(sampul, mau) {
			t.Fatalf("sampul kurang %q", mau)
		}
	}
	for _, mau := range []string{"Assalamu’alaikum Budi,", ">Ikhwan<", "Tombol tidak berfungsi? Buka", ">learning.gongaji.id/kelas-demo</a>"} {
		if !strings.Contains(badan, mau) {
			t.Fatalf("badan kurang %q", mau)
		}
	}
	if strings.Contains(badan, "Ajukan kelas demo") {
		t.Fatal("tombol ikut tercetak di badan")
	}
	// Nominal pendek tampil lebih besar dari tanggal.
	if !strings.Contains(Surat{Judul: "J", Sorotan: "Rp450.000"}.HTML(merekUji()), "font:800 34px/1.2") {
		t.Fatal("sorotan pendek tidak tampil 34px")
	}
	teks := s.TeksPolos()
	if !strings.Contains(teks, "[Kelas demo]\n\nJadwal kelas demo dibuka\n\nSenin, 7 Desember 2026\n09.48 WIB · <Meet>") {
		t.Fatalf("sorotan tak muncul sesudah judul di teks polos:\n%s", teks)
	}
}

// Kode tampil sebagai sorotan monospace di SAMPUL, bukan di kotak badan; tidak
// pernah bocor ke preheader.
func TestKodeDiSampul(t *testing.T) {
	s := Surat{Judul: "Atur ulang kata sandi", Status: "Kode sekali pakai", Sapaan: "Halo,",
		Teks: "Masukkan kode di atas.", Kode: "482107", KodeKeterangan: "Berlaku 10 menit"}
	h := s.HTML(merekUji())
	sampul := bagian(h, `class="px sb-sampul"`, `class="px sb-kartu"`)
	if !strings.Contains(sampul, ">482107</div>") || !strings.Contains(sampul, "Berlaku 10 menit") || !strings.Contains(sampul, "monospace") {
		t.Fatal("kode tidak tampil di sampul sebagai monospace")
	}
	if !strings.Contains(sampul, "font:700 38px/1.2") {
		t.Fatal("kode pendek tidak tampil 38px")
	}
	if strings.Contains(bagian(h, `class="px sb-kartu"`, "</body>"), "482107") {
		t.Fatal("kode masih tercetak di badan")
	}
	if strings.Contains(s.preheader(), "482107") {
		t.Fatal("kode bocor ke preheader")
	}
	if !strings.Contains(Surat{Judul: "J", Kode: "BSW-ABCD-1234"}.HTML(merekUji()), "font:700 26px/1.2") {
		t.Fatal("kode panjang tidak diperkecil")
	}
}

// Pemanggil lama (tanpa Sorotan/PolaURL, Merek dibangun tangan) tetap
// menghasilkan surel utuh: sampul polos, tanpa blok sorotan kosong.
func TestKompatibelPemanggilLama(t *testing.T) {
	m := Merek{Nama: "Lama", WarnaPrimer: "#5145b9", WarnaPekat: "#3f3596", WarnaAksen: "#ffc748"}
	h := Surat{Judul: "J", Teks: "isi", CTALabel: "Buka", CTAURL: "https://x"}.HTML(m)
	if strings.Contains(h, "background-image") || strings.Contains(h, ` background="`) {
		t.Fatal("pola dipasang padahal PolaURL kosong")
	}
	if strings.Contains(h, "font:800 23px") || strings.Contains(h, "font:800 34px") || strings.Contains(h, "monospace") {
		t.Fatal("blok sorotan/kode kosong ikut dirender")
	}
	if !strings.Contains(h, `bgcolor="#3f3596"`) || !strings.Contains(h, "background-color:#3f3596") {
		t.Fatal("warna pekat sampul hilang")
	}
	// Tanpa isi badan: sampul jadi kartu utuh (radius keempat sudut), tanpa badan.
	h = Surat{Judul: "Hanya judul"}.HTML(m)
	if strings.Contains(h, `class="px sb-kartu"`) || !strings.Contains(h, "border-radius:20px;padding:26px") {
		t.Fatal("surel tanpa badan masih merender badan kosong")
	}
}

// Pola sampul: PNG lewat atribut background= + background-image (petak 20px),
// dengan background-color/bgcolor cadangan. URL yang tak aman diabaikan.
func TestPolaSampul(t *testing.T) {
	m := merekUji()
	if m.PolaURL != "https://learning.gongaji.id/surel/pola-titik-harakat.png" {
		t.Fatalf("PolaURL GoNgaji salah: %q", m.PolaURL)
	}
	h := Surat{Judul: "J", Teks: "isi"}.HTML(m)
	for _, mau := range []string{
		`background="https://learning.gongaji.id/surel/pola-titik-harakat.png"`,
		`background-image:url(https://learning.gongaji.id/surel/pola-titik-harakat.png)`,
		`background-size:20px 20px`, `bgcolor="#3f3596"`, `background-color:#3f3596`,
	} {
		if !strings.Contains(h, mau) {
			t.Fatalf("pola sampul kurang %q", mau)
		}
	}
	if strings.Contains(h, ".svg") {
		t.Fatal("SVG dipakai di surel (Gmail tidak merendernya)")
	}
	m.PolaURL = `https://x/a.png);background:url(javascript:1`
	if h := (Surat{Judul: "J"}).HTML(m); strings.Contains(h, "background-image") || strings.Contains(h, "javascript") {
		t.Fatal("PolaURL tak aman tidak diabaikan")
	}
	if GoNgaji("").PolaURL != "" {
		t.Fatal("basis kosong tak boleh menghasilkan PolaURL relatif")
	}
}

// Nada → warna eyebrow di atas sampul; teks status tetap tercetak.
func TestNadaEyebrow(t *testing.T) {
	for nada, warna := range map[Nada]string{NadaInfo: "#ffc748", "": "#ffc748", NadaSukses: "#6ee7b7", NadaTunggu: "#fcd34d", NadaGagal: "#fca5a5"} {
		h := Surat{Judul: "J", Status: "Status " + string(nada), Nada: nada}.HTML(merekUji())
		eyebrow := bagian(h, "letter-spacing:.16em", "</div>")
		if !strings.Contains(eyebrow, "color:"+warna) || !strings.Contains(eyebrow, "Status "+string(nada)) {
			t.Fatalf("nada %q: eyebrow %q, mau warna %s", nada, eyebrow, warna)
		}
	}
}

// Ponsel ≤480px: sisi 22px, judul 24px, tombol penuh; mode gelap: sampul tetap
// pekat (background-color, bukan shorthand yang menghapus pola).
func TestPonselDanGelap(t *testing.T) {
	h := Surat{Judul: "J", Teks: "isi"}.HTML(merekUji())
	for _, mau := range []string{"@media (max-width:480px)", ".px{padding-left:22px!important", ".h1{font-size:24px!important;}",
		".cta{width:100%!important;}", ".cta a{display:block!important", ".sb-sampul{background-color:#2b2568!important;}"} {
		if !strings.Contains(h, mau) {
			t.Fatalf("lapisan <style> kurang %q", mau)
		}
	}
}

// Kaki: alasan + "Atur notifikasi" bila TautanPengaturan diisi.
func TestKakiAturNotifikasi(t *testing.T) {
	m := merekUji()
	h := Surat{Judul: "J", Alasan: "Kamu menerima surel ini karena X."}.HTML(m)
	if strings.Contains(h, "Atur notifikasi") {
		t.Fatal("tautan pengaturan muncul padahal kosong")
	}
	m.TautanPengaturan = "https://learning.gongaji.id/profil/notifikasi"
	h = Surat{Judul: "J", Alasan: "Kamu menerima surel ini karena X."}.HTML(m)
	if !strings.Contains(h, `karena X. <a class="sb-tautan" href="https://learning.gongaji.id/profil/notifikasi"`) ||
		!strings.Contains(h, ">Atur notifikasi</a>") || !strings.Contains(h, ">Tanya jawab</a>") {
		t.Fatal("kaki tidak memuat alasan + Atur notifikasi + Tanya jawab")
	}
}

// Merek Qursus: sampul cerah — tautan versi tua, eyebrow pucat, dan palet gelap biru;
// tak ada sisa indigo di keluarannya. Merek Go Ngaji tetap memakai palet lamanya.
func TestMerekQursus(t *testing.T) {
	s := Surat{
		Judul: "Izin disetujui", Status: "Disetujui", Nada: NadaSukses,
		Sorotan: "Sabtu, 26 Des", SorotanKet: "Pukul 05.00 WIB",
		ParagrafHTML: []string{"Isi."}, Langkah: []string{"Buka kelas."},
		CTALabel: "Buka", CTAURL: "https://contoh.id/x",
	}
	h := s.HTML(Qursus("https://contoh.id"))
	for _, w := range []string{"background-color:#10a8e5;", "color:#0371a1;", "#e3fdec", ".sb-sampul{background-color:#11425a", ".sb-tautan{color:#58bdf1"} {
		if !strings.Contains(h, w) {
			t.Errorf("merek Qursus tak memuat %q", w)
		}
	}
	for _, w := range []string{"#5145b9", "#3f3596", "#2b2568", "#d6d3f0", "#ecebfb", "#262347", "#a5a0f5"} {
		if strings.Contains(h, w) {
			t.Errorf("sisa warna indigo %s di merek Qursus", w)
		}
	}
	if g := s.HTML(GoNgaji("https://contoh.id")); !strings.Contains(g, "background-color:#3f3596;") || !strings.Contains(g, ".sb-sampul{background-color:#2b2568") {
		t.Error("palet Go Ngaji berubah")
	}
}

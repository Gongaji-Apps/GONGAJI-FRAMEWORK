package database

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Default pool bila Config dibiarkan 0. Sebelumnya 0 berarti TANPA BATAS koneksi
// (perilaku database/sql). Di Cloud Run, total koneksi ke Postgres adalah
// max-instances × MaxOpenConns per service, dan jumlah seluruh service harus tetap
// di bawah max_connections server — tanpa batas, lonjakan trafik bisa menghabiskan
// slot koneksi dan menjatuhkan SEMUA service yang memakai DB yang sama.
const (
	DefaultMaxOpenConns = 10
	DefaultMaxIdleConns = 5
	DefaultMaxLifetime  = 30 * time.Minute

	// DefaultConnectTimeout membatasi waktu membuka SATU koneksi baru. Tanpa batas,
	// saat server DB tak terjangkau setiap request menunggu sampai TCP connect
	// menyerah sendiri (~127 detik di Linux) atau sampai request timeout Cloud Run
	// (300 detik) — kejadian 29 Okt 2026: semua endpoint menggantung 2–5 menit.
	DefaultConnectTimeout = 10 * time.Second
)

type Config struct {
	Host         string
	User         string
	Password     string
	DBName       string
	Port         string
	SSLMode      string
	TimeZone     string
	MaxOpenConns int           // 0 = DefaultMaxOpenConns
	MaxIdleConns int           // 0 = DefaultMaxIdleConns (dipangkas ke MaxOpenConns)
	MaxLifetime  time.Duration // 0 = DefaultMaxLifetime
	LogLevel     logger.LogLevel

	// StatementTimeout (opsional) menyetel server-side statement_timeout per koneksi
	// sebagai pengaman query lambat. 0 = tidak diaktifkan (perilaku lama).
	StatementTimeout time.Duration

	// DisableJIT (opsional) mematikan kompilasi JIT Postgres di koneksi ini (jit=off). JIT
	// menguntungkan kueri analitik yang berjalan belasan detik; untuk API, kompilasinya bisa
	// berkali lipat lebih lama daripada kuerinya (26 Des 2026: daftar grup QURSUS 2,4 detik,
	// 0,3 detik tanpa JIT — hanya 20 baris yang dibaca). false = mengikuti setelan server.
	DisableJIT bool

	// ForceCustomPlan (opsional) membuat Postgres selalu merencanakan kueri menurut parameternya
	// (plan_cache_mode=force_custom_plan). Bawaannya, sesudah lima kali dipakai pada koneksi yang
	// sama, prepared statement boleh beralih ke rencana generik; untuk kueri bersaringan opsional
	// (`$1 = '' OR kolom = $1`) rencana itu bisa ratusan kali lebih lambat, dan gejalanya
	// menyesatkan: laporan yang tadinya cepat mendadak lambat. false = mengikuti setelan server.
	ForceCustomPlan bool

	// ConnectTimeout membatasi pembukaan koneksi baru (connect_timeout libpq, dibulatkan
	// ke atas ke detik penuh). 0 = DefaultConnectTimeout.
	ConnectTimeout time.Duration

	// SkipDefaultTransaction (opsional) mematikan transaksi implisit GORM pada setiap
	// Create/Update/Delete. Tiap operasi tulis jadi hemat 2 round-trip (BEGIN/COMMIT)
	// — terasa bila DB diakses lewat jaringan jauh. Operasi satu statement tetap
	// atomik; yang hilang hanya atomisitas Create/Save BERSAMA asosiasi (GORM menulis
	// beberapa statement) — bungkus kasus itu dengan BaseTransaction. false = perilaku lama.
	SkipDefaultTransaction bool

	// PrepareStmt (opsional) meng-cache prepared statement per koneksi sehingga query
	// berulang tak di-parse ulang oleh server. JANGAN aktifkan bila koneksi lewat
	// PgBouncer mode transaction/statement (prepared statement tak terbawa antar koneksi).
	// false = perilaku lama.
	PrepareStmt bool
}

// gormConfig dan poolSettings dipisah dari NewPostgres sebagai seam test:
// keduanya murni, jadi bisa diuji tanpa server Postgres.
func gormConfig(cfg Config) *gorm.Config {
	return &gorm.Config{
		Logger:                 logger.Default.LogMode(cfg.LogLevel),
		SkipDefaultTransaction: cfg.SkipDefaultTransaction,
		PrepareStmt:            cfg.PrepareStmt,
	}
}

func poolSettings(cfg Config) (maxOpen int, maxIdle int, maxLifetime time.Duration) {
	maxOpen = cfg.MaxOpenConns
	if maxOpen <= 0 {
		maxOpen = DefaultMaxOpenConns
	}

	maxIdle = cfg.MaxIdleConns
	if maxIdle <= 0 {
		maxIdle = DefaultMaxIdleConns
	}
	if maxIdle > maxOpen {
		maxIdle = maxOpen
	}

	maxLifetime = cfg.MaxLifetime
	if maxLifetime <= 0 {
		maxLifetime = DefaultMaxLifetime
	}

	return maxOpen, maxIdle, maxLifetime
}

// buildDSN juga murni (seam test), seperti gormConfig dan poolSettings.
func buildDSN(cfg Config) string {
	connectTimeout := cfg.ConnectTimeout
	if connectTimeout <= 0 {
		connectTimeout = DefaultConnectTimeout
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s connect_timeout=%d",
		cfg.Host,
		cfg.User,
		cfg.Password,
		cfg.DBName,
		cfg.Port,
		cfg.SSLMode,
		cfg.TimeZone,
		int64((connectTimeout+time.Second-1)/time.Second),
	)

	if opsi := opsiServer(cfg); len(opsi) > 0 {
		dsn += " options='-c " + strings.Join(opsi, " -c ") + "'"
	}

	return dsn
}

// opsiServer: setelan server per koneksi yang diminta Config, siap dirangkai ke `options`.
func opsiServer(cfg Config) []string {
	var opsi []string
	if cfg.StatementTimeout > 0 {
		opsi = append(opsi, fmt.Sprintf("statement_timeout=%d", cfg.StatementTimeout.Milliseconds()))
	}
	if cfg.DisableJIT {
		opsi = append(opsi, "jit=off")
	}
	if cfg.ForceCustomPlan {
		opsi = append(opsi, "plan_cache_mode=force_custom_plan")
	}
	return opsi
}

func NewPostgres(cfg Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(buildDSN(cfg)), gormConfig(cfg))

	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	maxOpen, maxIdle, maxLifetime := poolSettings(cfg)

	sqlDB.SetMaxOpenConns(maxOpen)
	sqlDB.SetMaxIdleConns(maxIdle)
	sqlDB.SetConnMaxLifetime(maxLifetime)

	return db, nil
}

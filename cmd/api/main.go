package main

import (
	"context"
	"database/sql"
	"expvar"
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	_ "github.com/lib/pq"
	"github.com/onahvictor/greenlightapi/internal/data"
	"github.com/onahvictor/greenlightapi/internal/jsonlog"
	"github.com/onahvictor/greenlightapi/internal/mailer"
	"github.com/onahvictor/greenlightapi/internal/vcs"
)

var (
	version = vcs.Version()
)

type config struct {
	port int
	env  string
	db   struct {
		dsn          string
		maxOpenConns int
		maxIdleConns int
		maxIdleTime  string
	}
	limiter struct {
		rps     float64
		burst   int
		enabled bool
	}
	smtp struct {
		host     string
		port     int
		username string
		password string
		sender   string
	}
	cors struct {
		trustedOrigins []string
	}
}

type application struct {
	config *config
	logger *jsonlog.Logger
	store  *data.Store
	mailer mailer.Mailer
	wg     sync.WaitGroup
}

func main() {
	var config config

	flag.IntVar(&config.port, "port", 4000, "API Sever Port")
	flag.StringVar(&config.env, "env", "development", "Enviroment (development|staging|production)")
	//db config
	flag.StringVar(&config.db.dsn, "db-dsn", "", "PostgreSQL DSN")
	flag.IntVar(&config.db.maxOpenConns, "db-max-open-cons", 25, "Postgres max open connections")
	flag.IntVar(&config.db.maxIdleConns, "db-max-idle-conns", 25, "Postgres max idle connections")
	flag.StringVar(&config.db.maxIdleTime, "db-max-idle-Time", "15m", "Postgres max connection idle time")
	//limiter config
	flag.Float64Var(&config.limiter.rps, "limiter-rps", 2, "Rate limiter Maximum request per Second")
	flag.IntVar(&config.limiter.burst, "limiter-burst", 4, "Rate limiter Maximum burst")
	flag.BoolVar(&config.limiter.enabled, "limiter-enabled", true, "Enable Rate Limiter")
	//smpt config
	flag.StringVar(&config.smtp.host, "smtp-host", "sandbox.smtp.mailtrap.io", "SMTP host")
	flag.IntVar(&config.smtp.port, "smtp-port", 2525, "SMTP port")
	flag.StringVar(&config.smtp.username, "smtp-username", "96d02e4045225c", "SMTP username")
	flag.StringVar(&config.smtp.password, "smtp-password", "8280110223200d", "SMTP password")
	flag.StringVar(&config.smtp.sender, "smtp-sender", "onahvictorc@gmail.com", "SMTP sender")

	flag.Func("cors-trusted-origins", "Trusted CORS origins (space separated)", func(val string) error {
		config.cors.trustedOrigins = strings.Fields(val)
		return nil
	})

	displayVersion := flag.Bool("version", false, "Display version")
	flag.Parse()

	if *displayVersion {
		fmt.Printf("Version:\t%s\n", version)
		os.Exit(0)
	}

	logger := jsonlog.New(os.Stdout, jsonlog.LevelInfo)

	db, err := openDB(&config)
	if err != nil {
		logger.PrintFatal(err, nil)
	}
	defer db.Close()
	logger.PrintInfo("database connection pool esterblished", nil)

	expvar.NewString("version").Set(version)
	//publish the number of active goroutines
	expvar.Publish("goroutines", expvar.Func(func() any {
		return runtime.NumGoroutine()
	}))
	//publish databases connection pool stats
	expvar.Publish("database", expvar.Func(func() any {
		return db.Stats()
	}))
	//publish the current unix timestamp
	expvar.Publish("timestamp", expvar.Func(func() any {
		return time.Now().Unix()
	}))

	app := &application{
		config: &config,
		logger: logger,
		store:  data.NewStore(db),
		mailer: mailer.NewMailer(config.smtp.host, config.smtp.port, config.smtp.username, config.smtp.password, config.smtp.sender),
	}

	err = app.serve()
	if err != nil {
		logger.PrintFatal(err, nil)
	}
}

// opens and configures database
func openDB(cfg *config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.db.dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(cfg.db.maxOpenConns)
	db.SetMaxIdleConns(cfg.db.maxIdleConns)

	duration, err := time.ParseDuration(cfg.db.maxIdleTime)
	if err != nil {
		return nil, err
	}
	db.SetConnMaxIdleTime(duration)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		return nil, err
	}

	return db, nil
}

package config

import (
	"log"
	"os"

	"github.com/sirupsen/logrus"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// SetupLogrus initializes and returns a configured logrus logger
func SetupLogrus() *logrus.Logger {
	appLog := logrus.New()
	appLog.SetOutput(os.Stdout)
	appLog.SetLevel(logrus.DebugLevel)
	appLog.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})
	return appLog
}

// SetupGormDB initializes GORM DB with SQLite and returns it
func SetupGormDB(appLog *logrus.Logger) (*gorm.DB, error) {
	dbLog := logger.New(
		log.New(os.Stdout, "\r\n[DB] ", log.LstdFlags),
		logger.Config{
			SlowThreshold:             0,
			LogLevel:                  logger.Info,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)

	db, err := gorm.Open(sqlite.Open("books.db"), &gorm.Config{
		Logger: dbLog,
	})
	if err != nil {
		return nil, err
	}
	return db, nil
}

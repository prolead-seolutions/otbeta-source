package gormpersistence

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// OpenDatabase initializes GORM with either SQLite or PostgreSQL and runs AutoMigrate.
func OpenDatabase(driver, dsn string) (*gorm.DB, error) {
	var dialector gorm.Dialector
	switch driver {
	case "postgres", "pg":
		dialector = postgres.Open(dsn)
	case "sqlite", "":
		dialector = sqlite.Open(dsn)
	default:
		return nil, fmt.Errorf("unsupported DB driver %q (expected sqlite or postgres)", driver)
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(
		&AuditModel{},
		&RuleModel{},
		&PhysicianQueryModel{},
		&GuidelineModel{},
		&QueryAuditEventModel{},
		&PHIAccessLogModel{},
		&UserModel{},
		&RevokedTokenModel{},
	); err != nil {
		return nil, err
	}

	return db, nil
}

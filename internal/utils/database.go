package utils

import (
	"context"
	"fmt"

	"go-teltonika/internal/config"
	"go-teltonika/internal/models"
	"go-teltonika/pkg/postgres"

	"github.com/jackc/pgx/v5"
)

var db *postgres.DB

func InitDB(cfg *config.Config) error {
	connStr := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s",
		cfg.PGUser, cfg.PGPassword, cfg.PGHost, cfg.PGPort, cfg.PGDatabase,
	)

	var err error
	db, err = postgres.NewDB(connStr, cfg.PGMaxConn)
	return err
}

func GetDB() *postgres.DB {
	return db
}

func EnsureSchema() error {
	ctx := context.Background()

	queries := []string{
		`CREATE TABLE IF NOT EXISTS teltonika_logs (
            id BIGSERIAL PRIMARY KEY,
            imei TEXT NOT NULL,
            "timestamp" TIMESTAMPTZ NOT NULL,
            priority INT,
            longitude DOUBLE PRECISION,
            latitude DOUBLE PRECISION,
            altitude INT,
            angle INT,
            satellites INT,
            speed INT,
            io_data JSONB,
            created_at TIMESTAMPTZ DEFAULT now()
        )`,

		`CREATE INDEX IF NOT EXISTS idx_teltonika_imei_ts ON teltonika_logs (imei, "timestamp" DESC)`,
	}

	for _, query := range queries {
		if _, err := db.Pool.Exec(ctx, query); err != nil {
			return fmt.Errorf("executing schema query: %w", err)
		}
	}

	return nil
}

func SaveTeltonikaRecords(imei string, records []models.TeltonikaRecord) error {
	if len(records) == 0 {
		return nil
	}

	ctx := context.Background()
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO teltonika_logs 
		(imei, "timestamp", priority, longitude, latitude, altitude, angle, satellites, speed, io_data)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	batch := &pgx.Batch{}
	for _, rec := range records {
		// Convert map[uint16]interface{} to map[string]interface{} for JSONB compatibility
		ioData := make(map[string]interface{})
		for k, v := range rec.IOElements {
			ioData[fmt.Sprintf("%d", k)] = v
		}

		batch.Queue(query, 
			imei, 
			rec.Timestamp, 
			rec.Priority, 
			rec.Longitude, 
			rec.Latitude, 
			rec.Altitude, 
			rec.Angle, 
			rec.Satellites, 
			rec.Speed, 
			ioData,
		)
	}

	br := tx.SendBatch(ctx, batch)
	defer br.Close()

	for i := 0; i < batch.Len(); i++ {
		if _, err := br.Exec(); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

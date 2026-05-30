package seed

import (
	"context"
	"database/sql"
	"log"

	"github.com/aleconstancio/thoth/go-libs/auth"
	"github.com/aleconstancio/thoth/go-libs/db"
	"github.com/aleconstancio/thoth/go-libs/util/idgen"
)

type Config struct {
	AdminEmail    string
	AdminPassword string
}

func Run(ctx context.Context, database *sql.DB, cfg Config) error {
	repo := db.NewAuthRepository(database)

	tenant, err := repo.GetTenantBySlug(ctx, "default")
	if err != nil {
		return err
	}
	if tenant != nil {
		log.Println("seed: default tenant already exists, skipping")
		return nil
	}

	tenantID := idgen.NewID()
	err = repo.CreateTenant(ctx, tenantID, "Default", "default")
	if err != nil {
		return err
	}

	userID := idgen.NewID()
	hash, err := auth.HashPassword(cfg.AdminPassword)
	if err != nil {
		return err
	}
	err = repo.CreateUser(ctx, userID, cfg.AdminEmail, hash, "Admin")
	if err != nil {
		return err
	}

	err = repo.AddUserToTenant(ctx, userID, tenantID, "admin")
	if err != nil {
		return err
	}

	log.Printf("seed: created default tenant (%s) and admin user (%s)", tenantID, cfg.AdminEmail)
	return nil
}

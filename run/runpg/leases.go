package runpg

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/aleconstancio/probat/run"
)

// Lease implements run.Store.
func (s *PostgresStore) Lease(ctx context.Context, tenantID, runID string, req run.LeaseRequest) (*run.Run, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	if req.Owner == "" || req.TTL <= 0 {
		return nil, fmt.Errorf("%w: owner and positive ttl are required", run.ErrInvalidLease)
	}

	var (
		out       *run.Run
		exhausted *run.Run
	)
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		curRun, err := s.lockRun(ctx, tx, tenantID, runID)
		if err != nil {
			return err
		}
		now := s.nowTime()

		switch curRun.Status {
		case run.StatusQueued:
			out, exhausted, err = s.claim(ctx, tx, tenantID, curRun, req, now)
			return err
		case run.StatusRunning:
			if curRun.LeaseOwner != "" && now.Before(curRun.LeaseUntil) {
				if curRun.LeaseOwner != req.Owner {
					return fmt.Errorf("%w: %s", run.ErrLeaseHeld, curRun.LeaseOwner)
				}
				curRun.LeaseUntil = now.Add(req.TTL)
				curRun.UpdatedAt = now
				if _, err = tx.ExecContext(ctx, queryTouchRun, tenantID, runID, now); err != nil {
					return fmt.Errorf("renew run lease: %w", err)
				}
				if leaseErr := upsertLease(ctx, tx, tenantID, runID, req.Owner, curRun.LeaseUntil, now); leaseErr != nil {
					return leaseErr
				}
				out = curRun
				return nil
			}
			out, exhausted, err = s.claim(ctx, tx, tenantID, curRun, req, now)
			return err
		case run.StatusWaiting, run.StatusBlocked:
			return fmt.Errorf("%w: %s run requires resume", run.ErrInvalidTransition, curRun.Status)
		default:
			return fmt.Errorf("%w: cannot lease %s run", run.ErrRunTerminal, curRun.Status)
		}
	})
	if err != nil {
		return nil, err
	}
	if exhausted != nil {
		return nil, fmt.Errorf("%w: %d/%d", run.ErrAttemptsExhausted, exhausted.Attempts, exhausted.MaxAttempts)
	}
	return out, nil
}

// ReapTenant releases expired leases for a single tenant inside a FORCE RLS transaction.
func (s *PostgresStore) ReapTenant(ctx context.Context, tenantID string) ([]run.Run, error) {
	if tenantID == "" {
		return nil, fmt.Errorf("%w: tenant id is required", run.ErrInvalidRequest)
	}
	var reaped []run.Run
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		now := s.nowTime()
		rows, err := tx.QueryContext(ctx, queryReapTenantCandidates, tenantID, now)
		if err != nil {
			return fmt.Errorf("select expired tenant leases: %w", err)
		}
		for rows.Next() {
			curRun, scanErr := scanRun(rows)
			if scanErr != nil {
				_ = rows.Close()
				return fmt.Errorf("scan reap candidate: %w", scanErr)
			}
			if curRun.MaxAttempts > 0 && curRun.Attempts >= curRun.MaxAttempts {
				curRun.Status = run.StatusExpired
			} else {
				curRun.Status = run.StatusQueued
			}
			curRun.LeaseOwner = ""
			curRun.LeaseUntil = time.Time{}
			curRun.UpdatedAt = now
			reaped = append(reaped, *curRun)
		}
		if err = rows.Err(); err != nil {
			_ = rows.Close()
			return fmt.Errorf("select expired tenant leases: %w", err)
		}
		if err = rows.Close(); err != nil {
			return fmt.Errorf("select expired tenant leases: %w", err)
		}
		for i := range reaped {
			curRun := &reaped[i]
			if _, err = tx.ExecContext(ctx, queryUpdateRunStatus, curRun.TenantID, curRun.ID, string(curRun.Status), now); err != nil {
				return fmt.Errorf("update reaped run: %w", err)
			}
			if _, err = tx.ExecContext(ctx, queryClearRunLease, curRun.TenantID, curRun.ID); err != nil {
				return fmt.Errorf("clear reaped lease: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return reaped, nil
}

// Reap implements run.Store. It scans every tenant (requires a reaper role or disabled RLS);
// prefer ReapTenant in multi-tenant FORCE RLS deployments.
func (s *PostgresStore) Reap(ctx context.Context) ([]run.Run, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin reap: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := s.nowTime()
	rows, err := tx.QueryContext(ctx, queryReapCandidates, now)
	if err != nil {
		return nil, fmt.Errorf("select expired leases: %w", err)
	}
	defer func() { _ = rows.Close() }()
	reaped := make([]run.Run, 0)
	for rows.Next() {
		curRun, scanErr := scanRun(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan reap candidate: %w", scanErr)
		}
		if curRun.MaxAttempts > 0 && curRun.Attempts >= curRun.MaxAttempts {
			curRun.Status = run.StatusExpired
		} else {
			curRun.Status = run.StatusQueued
		}
		curRun.LeaseOwner = ""
		curRun.LeaseUntil = time.Time{}
		curRun.UpdatedAt = now
		reaped = append(reaped, *curRun)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("select expired leases: %w", err)
	}
	if err = rows.Close(); err != nil {
		return nil, fmt.Errorf("select expired leases: %w", err)
	}

	for i := range reaped {
		curRun := &reaped[i]
		if _, err = tx.ExecContext(ctx, queryUpdateRunStatus, curRun.TenantID, curRun.ID, string(curRun.Status), now); err != nil {
			return nil, fmt.Errorf("update reaped run: %w", err)
		}
		if _, err = tx.ExecContext(ctx, queryClearRunLease, curRun.TenantID, curRun.ID); err != nil {
			return nil, fmt.Errorf("clear reaped lease: %w", err)
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit reap: %w", err)
	}
	return reaped, nil
}

func (s *PostgresStore) claim(
	ctx context.Context,
	tx *sql.Tx,
	tenantID string,
	curRun *run.Run,
	req run.LeaseRequest,
	now time.Time,
) (claimed, exhausted *run.Run, err error) {
	if curRun.MaxAttempts > 0 && curRun.Attempts >= curRun.MaxAttempts {
		curRun.Status = run.StatusExpired
		curRun.LeaseOwner = ""
		curRun.LeaseUntil = time.Time{}
		curRun.UpdatedAt = now
		if _, err = tx.ExecContext(ctx, queryUpdateRunStatus, tenantID, curRun.ID, string(run.StatusExpired), now); err != nil {
			return nil, nil, fmt.Errorf("expire run: %w", err)
		}
		if _, err = tx.ExecContext(ctx, queryClearRunLease, tenantID, curRun.ID); err != nil {
			return nil, nil, fmt.Errorf("clear run lease: %w", err)
		}
		return nil, curRun, nil
	}

	curRun.Status = run.StatusRunning
	curRun.Attempts++
	curRun.LeaseOwner = req.Owner
	curRun.LeaseUntil = now.Add(req.TTL)
	curRun.UpdatedAt = now
	if _, err = tx.ExecContext(ctx, queryUpdateRunLease,
		tenantID, curRun.ID, string(run.StatusRunning), curRun.Attempts, now,
	); err != nil {
		return nil, nil, fmt.Errorf("claim run lease: %w", err)
	}
	if leaseErr := upsertLease(ctx, tx, tenantID, curRun.ID, req.Owner, curRun.LeaseUntil, now); leaseErr != nil {
		return nil, nil, leaseErr
	}
	return curRun, nil, nil
}

func upsertLease(
	ctx context.Context,
	tx *sql.Tx,
	tenantID, runID, owner string,
	expiresAt, now time.Time,
) error {
	if _, err := tx.ExecContext(ctx, queryUpsertRunLease,
		tenantID, runID, owner, expiresAt, now,
	); err != nil {
		return fmt.Errorf("upsert run lease: %w", err)
	}
	return nil
}

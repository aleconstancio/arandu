-- Revert organizations back to tenants
DROP INDEX IF EXISTS idx_user_organizations_organization;
ALTER TABLE IF EXISTS organizations RENAME TO tenants;
ALTER TABLE IF EXISTS user_organizations RENAME TO user_tenants;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'user_tenants' AND column_name = 'organization_id') THEN
        ALTER TABLE user_tenants RENAME COLUMN organization_id TO tenant_id;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'sessions' AND column_name = 'organization_id') THEN
        ALTER TABLE sessions RENAME COLUMN organization_id TO tenant_id;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_user_tenants_tenant ON user_tenants(tenant_id);

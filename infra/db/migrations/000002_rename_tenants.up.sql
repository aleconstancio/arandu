-- Rename organizations to organizations
ALTER TABLE IF EXISTS organizations RENAME TO organizations;
ALTER TABLE IF EXISTS user_organizations RENAME TO user_organizations;

-- Rename foreign key columns
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'user_organizations' AND column_name = 'organization_id') THEN
        ALTER TABLE user_organizations RENAME COLUMN organization_id TO organization_id;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'sessions' AND column_name = 'organization_id') THEN
        ALTER TABLE sessions RENAME COLUMN organization_id TO organization_id;
    END IF;
END $$;

-- Rename indexes
DROP INDEX IF EXISTS idx_user_organizations_organization;
CREATE INDEX IF NOT EXISTS idx_user_organizations_organization ON user_organizations(organization_id);

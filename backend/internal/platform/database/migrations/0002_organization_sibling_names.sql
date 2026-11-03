-- Safety net for the Hierarchy aggregate (ADR-009): siblings that are not deleted never share a name.
-- Top-level organizations (parent_id NULL) are siblings of each other.
CREATE UNIQUE INDEX organizations_sibling_name_key
    ON organizations (COALESCE(parent_id, 0), name)
    WHERE deleted_at IS NULL;
